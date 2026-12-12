package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	laneshift "github.com/dply-io/laneshift/go"
)

//go:embed round2.html
var round2HTML []byte

func (r *round2) page(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Served-By", "go")
	w.Write(round2HTML)
}

// demoFlags are the flags the demo page exposes; they live in the Laravel cache like any shared flag.
var demoFlags = []string{"new-checkout", "dark-banner"}

// logRing keeps the last JSON log lines so the page can show what the lane logged.
type logRing struct {
	mu    sync.Mutex
	lines []string
}

func (l *logRing) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, ln := range strings.Split(strings.TrimRight(string(p), "\n"), "\n") {
		l.lines = append(l.lines, ln)
	}
	if len(l.lines) > 30 {
		l.lines = l.lines[len(l.lines)-30:]
	}
	return len(p), nil
}

func (l *logRing) last() []json.RawMessage {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]json.RawMessage, 0, len(l.lines))
	for i := len(l.lines) - 1; i >= 0; i-- { // newest first
		out = append(out, json.RawMessage(l.lines[i]))
	}
	return out
}

type round2 struct {
	*app
	sanctum  *laneshift.Sanctum
	limiter  *laneshift.RateLimiter
	features *laneshift.Features
	maint    *laneshift.Maintenance
	tracing  *laneshift.Tracing
	logs     *logRing
	downFile string
	otlp     bool
}

const sanctumSchema = `CREATE TABLE IF NOT EXISTS personal_access_tokens (
  id integer primary key autoincrement not null, tokenable_type varchar not null, tokenable_id integer not null,
  name text not null, token varchar(64) not null, abilities text, last_used_at datetime, expires_at datetime,
  created_at datetime, updated_at datetime);
CREATE UNIQUE INDEX IF NOT EXISTS personal_access_tokens_token_unique ON personal_access_tokens (token);`

func newRound2(a *app, cfg *laneshift.Config) (*round2, func(context.Context) error, error) {
	if _, err := a.db.Exec(sanctumSchema); err != nil {
		return nil, nil, err
	}
	r := &round2{app: a, logs: &logRing{}, otlp: cfg.Tracing.OTLPEndpoint != ""}
	r.sanctum = laneshift.NewSanctum(a.db)
	r.sanctum.TokenableType = `App\Models\User`
	r.limiter = laneshift.NewRateLimiter(a.cache)
	r.features = laneshift.NewFeatures(a.cache, "go")
	// storage/framework/down sits next to storage/laneshift/config.json in the Laravel app.
	r.downFile = filepath.Join(filepath.Dir(filepath.Dir(configPath())), "framework", "down")
	r.maint = &laneshift.Maintenance{File: r.downFile, Cache: a.cache,
		Except: []string{"/lane/go/round2", "/lane/go/maintenance*", "/lane/go/logs", "/__laneshift/*"}}
	logs := io.MultiWriter(os.Stdout, r.logs)
	tr, shutdown, err := laneshift.NewTracingFromConfig(cfg, "go", logs)
	if err != nil {
		return nil, nil, err
	}
	r.tracing = tr
	return r, shutdown, nil
}

func (r *round2) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /lane/go/round2", r.page)
	mux.HandleFunc("GET /lane/go/logs", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, map[string]any{"lane": "go", "lines": r.logs.last()})
	})

	// (12) shared rate limit: 5 per minute per client, same counter key as Laravel's `throttle:demo`.
	limited := r.limiter.Throttle("demo", func(req *http.Request) []laneshift.Limit {
		return []laneshift.Limit{laneshift.PerMinute(5).By(laneshift.ClientIP(req))}
	})
	mux.Handle("GET /lane/go/rate-limit", limited(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		key := laneshift.NamedKey("demo", laneshift.ClientIP(req))
		n, _ := r.limiter.Attempts(req.Context(), key)
		writeJSON(w, 200, map[string]any{"lane": "go", "ok": true, "attempts": n, "redis_key": r.cache.Prefix + key,
			"client_ip": laneshift.ClientIP(req)})
	})))
	mux.HandleFunc("POST /lane/go/rate-limit/reset", r.demoPost(func(w http.ResponseWriter, req *http.Request) {
		r.limiter.Clear(req.Context(), laneshift.NamedKey("demo", laneshift.ClientIP(req)))
		writeJSON(w, 200, map[string]any{"lane": "go", "cleared": true})
	}))

	// (11) Sanctum
	mux.HandleFunc("POST /lane/go/tokens", r.demoPost(r.createToken))
	mux.Handle("GET /lane/go/me", r.sanctum.Middleware()(http.HandlerFunc(r.me)))
	mux.Handle("GET /lane/go/me/export", r.sanctum.Middleware("export")(http.HandlerFunc(r.me)))

	// (13) tracing
	mux.HandleFunc("GET /lane/go/trace", r.trace)

	// (18) flags + maintenance
	mux.HandleFunc("GET /lane/go/features", r.listFeatures)
	mux.HandleFunc("POST /lane/go/features", r.demoPost(r.setFeature))
	mux.HandleFunc("GET /lane/go/maintenance", r.maintState)
	mux.HandleFunc("POST /lane/go/maintenance/down", r.demoPost(r.goDown))
	mux.HandleFunc("POST /lane/go/maintenance/up", r.demoPost(r.goUp))
}

// demoPost makes cross-site form posts impossible: the page sends a custom header, which forces a CORS
// preflight that this lane never answers.
func (r *round2) demoPost(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("X-Laneshift-Demo") != "1" {
			writeJSON(w, 400, map[string]any{"lane": "go", "error": "missing X-Laneshift-Demo header"})
			return
		}
		h(w, req)
	}
}

func (r *round2) createToken(w http.ResponseWriter, req *http.Request) {
	s := laneshift.FromContext(req.Context())
	id, ok := int64(0), false
	if s != nil {
		id, ok = s.UserIDInt()
	}
	if !ok {
		writeJSON(w, 401, map[string]any{"lane": "go", "error": "log in to the shop first (demo@example.com / password): tokens belong to the logged-in user"})
		return
	}
	var in struct {
		Abilities []string `json:"abilities"`
		Minutes   int      `json:"minutes"`
	}
	json.NewDecoder(req.Body).Decode(&in)
	if len(in.Abilities) == 0 {
		in.Abilities = []string{"read"}
	}
	var exp *time.Time
	if in.Minutes > 0 {
		t := time.Now().Add(time.Duration(in.Minutes) * time.Minute)
		exp = &t
	}
	plain, tok, err := r.sanctum.CreateToken(req.Context(), `App\Models\User`, strconv.FormatInt(id, 10), "go-lane-demo", in.Abilities, exp)
	if err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "token": plain, "id": tok.ID, "abilities": in.Abilities,
		"note": "shown once; Laravel's PersonalAccessToken::findToken() accepts it too"})
}

func (r *round2) me(w http.ResponseWriter, req *http.Request) {
	t := laneshift.TokenFromContext(req.Context())
	writeJSON(w, 200, map[string]any{"lane": "go", "user_id": t.TokenableID, "token_id": t.ID, "name": t.Name, "abilities": t.Abilities,
		"last_used_at": t.LastUsedAt, "via_session": t.Transient})
}

func (r *round2) trace(w http.ResponseWriter, req *http.Request) {
	tc := laneshift.TraceFromContext(req.Context())
	laneshift.LoggerFromContext(req.Context()).InfoContext(req.Context(), "trace endpoint hit", "note", "this line carries the same trace_id")
	writeJSON(w, 200, map[string]any{"lane": "go", "request_id": tc.RequestID, "trace_id": tc.TraceID, "span_id": tc.SpanID,
		"parent_span_id": tc.ParentSpanID, "traceparent": tc.Traceparent(), "sampled": tc.Sampled,
		"incoming_traceparent": req.Header.Get("traceparent"), "otlp_export": r.otlp})
}

func (r *round2) who(req *http.Request) laneshift.Who {
	w := laneshift.Who{Lane: "go"}
	if s := laneshift.FromContext(req.Context()); s != nil && s.Authenticated() {
		w.UserID = s.UserID
	}
	return w
}

func (r *round2) listFeatures(w http.ResponseWriter, req *http.Request) {
	who := r.who(req)
	out := []map[string]any{}
	for _, name := range demoFlags {
		fl, ok, _ := r.features.Get(req.Context(), name)
		out = append(out, map[string]any{"name": name, "exists": ok, "enabled": fl.Enabled, "percentage": fl.Percentage, "users": fl.Users, "lanes": fl.Lanes,
			"on_for_you": r.features.Enabled(req.Context(), name, who), "your_bucket": bucketOrNil(name, who.UserID),
			"cache_key": r.cache.Prefix + laneshift.FeaturePrefix + name})
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "user_id": who.UserID, "flags": out})
}

func bucketOrNil(name, user string) any {
	if user == "" {
		return nil
	}
	return laneshift.Bucket(name, user)
}

func (r *round2) setFeature(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Name       string   `json:"name"`
		Enabled    bool     `json:"enabled"`
		Percentage int      `json:"percentage"`
		Users      []string `json:"users"`
	}
	json.NewDecoder(req.Body).Decode(&in)
	known := false
	for _, n := range demoFlags {
		known = known || n == in.Name
	}
	if !known || in.Percentage < 0 || in.Percentage > 100 {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": "unknown flag or percentage outside 0..100", "flags": demoFlags})
		return
	}
	if err := r.features.Set(req.Context(), in.Name, laneshift.Flag{Enabled: in.Enabled, Percentage: in.Percentage, Users: in.Users}); err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	r.listFeatures(w, req)
}

func (r *round2) maintState(w http.ResponseWriter, req *http.Request) {
	d, down, err := r.maint.Data(req.Context())
	out := map[string]any{"lane": "go", "down": down, "file": r.downFile}
	if err != nil {
		out["error"] = err.Error()
	}
	if d != nil {
		out["retry"], out["secret"], out["status"] = d.Retry, d.Secret, d.Status
	}
	writeJSON(w, 200, out)
}

// goDown writes the same file `php artisan down --secret=letmein --retry=30` writes, so Laravel's own
// PreventRequestsDuringMaintenance reads it too.
func (r *round2) goDown(w http.ResponseWriter, req *http.Request) {
	payload, _ := json.MarshalIndent(map[string]any{"except": []string{}, "redirect": nil, "retry": 30, "refresh": nil, "secret": "letmein", "status": 503, "template": nil}, "", "    ")
	if err := os.MkdirAll(filepath.Dir(r.downFile), 0o755); err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	if err := os.WriteFile(r.downFile, payload, 0o644); err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	r.maintState(w, req)
}

func (r *round2) goUp(w http.ResponseWriter, req *http.Request) {
	os.Remove(r.downFile)
	r.maintState(w, req)
}

func configPath() string {
	if p := os.Getenv("LANESHIFT_CONFIG"); p != "" {
		return p
	}
	return laneshift.DefaultConfigPath
}
