// Package rails lets a Go lane share a Rails app's cookies, sessions, CSRF
// tokens and Rails.cache. See ../DESIGN.md for the formats.
package rails

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config is the "rails" key of the config.json written by `rake laneshift:export`.
type Config struct {
	Session struct {
		Store  string `json:"store"` // "cookie" or "cache"
		Cookie string `json:"cookie"`
		Key    []byte `json:"key"`
	} `json:"session"`
	SignedCookie struct {
		Key    []byte `json:"key"`
		Digest string `json:"digest"`
	} `json:"signed_cookie"`
	CSRF struct {
		PerForm     bool `json:"per_form"`
		OriginCheck bool `json:"origin_check"`
	} `json:"csrf"`
	Cache *struct {
		Redis     string `json:"redis"`
		Namespace string `json:"namespace"`
	} `json:"cache"`
}

// App is a lane's view of the Rails app.
type App struct {
	Cfg   Config
	Redis redis.Cmdable // nil when the app has no Redis cache
	Now   func() time.Time
}

// Open reads an exported config.json and prepares the Redis client.
func Open(path string) (*App, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f struct {
		Rails *Config `json:"rails"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("laneshift: %s: %w", path, err)
	}
	if f.Rails == nil {
		return nil, fmt.Errorf("laneshift: %s has no \"rails\" key: run `rake laneshift:export`", path)
	}
	return New(*f.Rails)
}

// New builds an App from a config.
func New(cfg Config) (*App, error) {
	if len(cfg.Session.Key) != 32 || len(cfg.SignedCookie.Key) == 0 {
		return nil, errors.New("laneshift: config has no cookie keys")
	}
	a := &App{Cfg: cfg, Now: time.Now}
	if cfg.Cache != nil {
		o, err := redis.ParseURL(cfg.Cache.Redis)
		if err != nil {
			return nil, err
		}
		a.Redis = redis.NewClient(o)
	}
	if cfg.Session.Store == "cache" && a.Redis == nil {
		return nil, errors.New("laneshift: cache session store needs a redis cache")
	}
	return a, nil
}

// Health answers `{"ok":true,"lane":"<lane>"}`; mount it on /__laneshift/health.
func Health(lane string) http.HandlerFunc {
	body, _ := json.Marshal(map[string]any{"ok": true, "lane": lane})
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}
}

// Auth says how this app signs users in. Every mechanism needs a lookup: a
// cookie alone cannot tell that a password changed or a session was destroyed.
type Auth struct {
	// Devise/Warden: the scope (usually "user") and the user's current
	// authenticatable_salt (encrypted_password[0, 29]).
	DeviseScope string
	DeviseSalt  func(ctx context.Context, userID any) (salt string, found bool, err error)
	// Rails 8 authentication: the user_id of a row in `sessions`.
	RailsSession func(ctx context.Context, sessionID int64) (userID any, found bool, err error)
}

// UserID returns the signed-in user, or ok=false for a guest. A broken store is an error, not a guest.
func (a *App) UserID(r *http.Request, auth Auth) (id any, ok bool, err error) {
	if auth.DeviseSalt != nil {
		s, err := a.Session(r)
		if err != nil && !errors.Is(err, ErrNoSession) {
			return nil, false, err
		}
		if s != nil {
			if uid, salt, ok := s.Warden(auth.DeviseScope); ok {
				current, found, err := auth.DeviseSalt(r.Context(), uid)
				if err != nil {
					return nil, false, err
				}
				if found && secureEqual([]byte(current), []byte(salt)) {
					return uid, true, nil
				}
			}
		}
	}
	if auth.RailsSession != nil {
		if sid, ok := a.RailsSessionID(r); ok {
			uid, found, err := auth.RailsSession(r.Context(), sid)
			if err != nil || !found {
				return nil, false, err
			}
			return uid, true, nil
		}
	}
	return nil, false, nil
}

func b64(s string) ([]byte, error) { return base64.StdEncoding.Strict().DecodeString(s) }
