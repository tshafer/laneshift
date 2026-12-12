// The demo's Go lane: whoami and visit, under /go and the movable /api.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"

	rails "github.com/dply-io/laneshift/adapters/rails/go"
	_ "modernc.org/sqlite"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	app, err := rails.Open(env("LANESHIFT_CONFIG", "../storage/laneshift/config.json"))
	if err != nil {
		log.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+env("DEMO_DB", "../storage/development.sqlite3")+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatal(err)
	}
	auth := rails.Auth{RailsSession: func(ctx context.Context, sid int64) (any, bool, error) {
		var id int64
		err := db.QueryRowContext(ctx, "SELECT user_id FROM sessions WHERE id = ?", sid).Scan(&id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return id, err == nil, err
	}}

	// user answers 401/500 itself and returns ok=false.
	user := func(w http.ResponseWriter, r *http.Request) (id any, email string, ok bool) {
		id, ok, err := app.UserID(r, auth)
		if err == nil && ok {
			err = db.QueryRowContext(r.Context(), "SELECT email_address FROM users WHERE id = ?", id).Scan(&email)
		}
		switch {
		case err != nil:
			log.Print(err)
			http.Error(w, "server error", http.StatusInternalServerError)
			return nil, "", false
		case !ok:
			http.Error(w, "Unauthenticated.", http.StatusUnauthorized)
			return nil, "", false
		}
		return id, email, true
	}

	mux := http.NewServeMux()
	mux.Handle("GET /__laneshift/health", rails.Health("go"))
	whoami := func(w http.ResponseWriter, r *http.Request) {
		id, email, ok := user(w, r)
		if !ok {
			return
		}
		out := map[string]any{"lane": "go", "runtime": "Go " + strings.TrimPrefix(runtime.Version(), "go"),
			"user": map[string]any{"id": id, "email": email}, "visits": 0}
		for _, key := range []string{"greeting", "visits", "last_write"} {
			v, found, err := app.CacheRead(r.Context(), key)
			if err != nil {
				log.Print(err)
				http.Error(w, "server error", http.StatusInternalServerError)
				return
			}
			if found {
				out[key] = v
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	}
	visit := func(w http.ResponseWriter, r *http.Request) {
		s, err := app.Session(r)
		if err != nil && !errors.Is(err, rails.ErrNoSession) {
			log.Print(err)
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		if !app.VerifyCSRF(r, s) {
			http.Error(w, "Invalid authenticity token.", http.StatusUnprocessableEntity)
			return
		}
		_, email, ok := user(w, r)
		if !ok {
			return
		}
		ctx := r.Context()
		_, err = app.CacheIncrement(ctx, "visits", 1, time.Hour)
		if err == nil {
			err = app.CacheWrite(ctx, "last_write", map[string]any{"lane": "go", "by": email}, time.Hour)
		}
		if err != nil {
			log.Print(err)
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/?lane=go&wrote=1", http.StatusSeeOther)
	}
	// /go/* stays put; /api/* is the route the proxy can move between runtimes.
	for _, prefix := range []string{"/go", "/api"} {
		mux.HandleFunc("GET "+prefix+"/whoami", whoami)
		mux.HandleFunc("POST "+prefix+"/visit", visit)
	}

	addr := env("LISTEN", "127.0.0.1:3919")
	log.Fatal((&http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}).ListenAndServe())
}
