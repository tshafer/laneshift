// Package helpers is the Laravel-flavoured layer over the raw laneshift package:
// boot once, then cache / lock / session / queue / throttle / flags / sanctum in one to three lines.
//
// Every helper is a thin wrapper. The raw API (github.com/tshafer/laneshift/go) is untouched and
// stays reachable through App.Raw*, and each helper's doc comment names the raw call it expands to
// on a "raw:" line. Nothing here uses reflection on a hot path.
//
//	app := helpers.MustBoot()
//	app.Cache.Put(ctx, "greeting", "hi", 300)
//	n, ok, _ := helpers.Get[int](ctx, app.Cache, "visits")
//	http.ListenAndServe(":7002", app.Web()(mux))
package helpers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/redis/go-redis/v9"
	laneshift "github.com/tshafer/laneshift/go"
)

// App is the booted lane: one value holding every collaborator the raw API needs, built from the
// same config the lane already uses (LANESHIFT_CONFIG, APP_KEY, REDIS_URL, CACHE_PREFIX, DB_URL).
type App struct {
	Lane string // lane name, default $LANESHIFT_LANE or "go"

	Config   *laneshift.Config
	Redis    *redis.Client
	DB       *sql.DB // nil unless DB_URL / WithDB; Sanctum and the database session driver need it
	Cache    *Cache
	Queue    *Queue
	Limiter  *laneshift.RateLimiter
	Features *laneshift.Features
	Sessions *laneshift.SessionManager
	Maint    *laneshift.Maintenance
	Tracing  *laneshift.Tracing
	Sanctum  *laneshift.Sanctum // nil without a DB

	log      *slog.Logger
	shutdown func(context.Context) error
}

// Option customises Boot. The zero configuration reads everything from the environment.
type Option func(*bootOpts)

type bootOpts struct {
	configPath string
	lane       string
	db         *sql.DB
	logs       io.Writer
	downFile   string
	except     []string
	rdb        *redis.Client
}

// WithConfig loads this config.json instead of $LANESHIFT_CONFIG.
func WithConfig(path string) Option { return func(o *bootOpts) { o.configPath = path } }

// WithLane names the lane (default $LANESHIFT_LANE, else "go").
func WithLane(name string) Option { return func(o *bootOpts) { o.lane = name } }

// WithDB supplies the *sql.DB instead of opening DB_URL.
func WithDB(db *sql.DB) Option { return func(o *bootOpts) { o.db = db } }

// WithLogs sends the JSON logs here instead of stdout.
func WithLogs(w io.Writer) Option { return func(o *bootOpts) { o.logs = w } }

// WithDownFile points maintenance mode at a storage/framework/down file
// (default: next to the config, ../framework/down, or $LANESHIFT_DOWN_FILE).
func WithDownFile(path string) Option { return func(o *bootOpts) { o.downFile = path } }

// WithMaintenanceExcept lists paths always served during maintenance (glob, * = any chars).
func WithMaintenanceExcept(paths ...string) Option {
	return func(o *bootOpts) { o.except = append(o.except, paths...) }
}

// WithRedis supplies the Redis client instead of building one from REDIS_URL.
func WithRedis(c *redis.Client) Option { return func(o *bootOpts) { o.rdb = c } }

// Boot builds the App once from LANESHIFT_CONFIG plus the environment.
//
// raw: LoadConfig("") + cfg.NewRedis() + NewCacheFromConfig + NewSessionManager + NewQueue +
// NewRateLimiter + NewFeatures + &Maintenance{...} + NewTracingFromConfig (+ NewSanctum with a DB).
func Boot(opts ...Option) (*App, error) {
	var o bootOpts
	for _, f := range opts {
		f(&o)
	}
	cfg, err := laneshift.LoadConfig(o.configPath)
	if err != nil {
		return nil, err
	}
	a := &App{Config: cfg, Lane: o.lane}
	if a.Lane == "" {
		a.Lane = os.Getenv("LANESHIFT_LANE")
	}
	if a.Lane == "" {
		a.Lane = "go"
	}
	if a.Redis = o.rdb; a.Redis == nil {
		if a.Redis, err = cfg.NewRedis(); err != nil {
			return nil, err
		}
	}
	if a.DB = o.db; a.DB == nil {
		if a.DB, err = openDB(); err != nil {
			return nil, err
		}
	}
	raw := laneshift.NewCacheFromConfig(a.Redis, cfg)
	a.Cache = &Cache{raw: raw}
	a.Limiter = laneshift.NewRateLimiter(raw)
	a.Features = laneshift.NewFeatures(raw, a.Lane)
	if a.Sessions, err = laneshift.NewSessionManager(cfg, a.Redis, a.DB); err != nil {
		return nil, err
	}
	a.Queue = newQueue(laneshift.NewQueue(cfg, a.Redis, a.DB, a.Lane))
	if a.DB != nil {
		a.Sanctum = laneshift.NewSanctum(a.DB)
		a.Sanctum.Sessions = a.Sessions
	}

	down := o.downFile
	if down == "" {
		down = os.Getenv("LANESHIFT_DOWN_FILE")
	}
	if down == "" {
		down = defaultDownFile()
	}
	except := append([]string{laneshift.HealthPath}, o.except...)
	a.Maint = &laneshift.Maintenance{File: down, Cache: raw, Except: except}

	logs := o.logs
	if logs == nil {
		logs = os.Stdout
	}
	if a.Tracing, a.shutdown, err = laneshift.NewTracingFromConfig(cfg, a.Lane, logs); err != nil {
		return nil, err
	}
	a.log = a.Tracing.Logger
	return a, nil
}

// MustBoot is Boot that exits the process on error (what a main() wants).
func MustBoot(opts ...Option) *App {
	a, err := Boot(opts...)
	if err != nil {
		fmt.Fprintln(os.Stderr, "laneshift: boot:", err)
		os.Exit(1)
	}
	return a
}

// Close flushes the span exporter. Call it on shutdown.
func (a *App) Close(ctx context.Context) error { return a.shutdown(ctx) }

// Logger is the app-level JSON logger (request code uses Ctx.Log, which adds the request id).
func (a *App) Logger() *slog.Logger { return a.log }

// ConfigPath is where the config was read from.
func (a *App) ConfigPath() string {
	if p := os.Getenv("LANESHIFT_CONFIG"); p != "" {
		return p
	}
	return laneshift.DefaultConfigPath
}

func defaultDownFile() string {
	p := os.Getenv("LANESHIFT_CONFIG")
	if p == "" {
		p = laneshift.DefaultConfigPath
	}
	// storage/laneshift/config.json -> storage/framework/down
	return filepath.Join(filepath.Dir(filepath.Dir(p)), "framework", "down")
}

// openDB opens DB_URL (Laravel 9+ style) when set. The driver must be linked into the binary
// (import _ "modernc.org/sqlite", _ "github.com/jackc/pgx/v5/stdlib", ...). No DB_URL = no DB.
func openDB() (*sql.DB, error) {
	raw := os.Getenv("DB_URL")
	if raw == "" {
		raw = os.Getenv("DATABASE_URL")
	}
	if raw == "" {
		return nil, nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("laneshift: DB_URL: %w", err)
	}
	driver, dsn := u.Scheme, raw
	switch u.Scheme {
	case "sqlite", "sqlite3":
		driver, dsn = "sqlite", strings.TrimPrefix(strings.TrimPrefix(raw, u.Scheme+"://"), u.Scheme+":")
	case "postgres", "postgresql", "pgsql":
		driver = "pgx"
	}
	if !hasDriver(driver) {
		return nil, fmt.Errorf("laneshift: DB_URL uses %q but no %q sql driver is linked in; import one with a blank import or pass WithDB", u.Scheme, driver)
	}
	return sql.Open(driver, dsn)
}

func hasDriver(name string) bool {
	for _, d := range sql.Drivers() {
		if d == name {
			return true
		}
	}
	return false
}

// ErrNoDB is returned by helpers that need a database when none was configured.
var ErrNoDB = errors.New("laneshift: no database configured (set DB_URL or pass helpers.WithDB)")
