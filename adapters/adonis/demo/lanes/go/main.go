// The demo's Go lane: who is logged in, and a shared cache entry.
package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	adonis "github.com/dply-io/laneshift/adapters/adonis/go"
	"github.com/redis/go-redis/v9"
	_ "modernc.org/sqlite"
)

func main() {
	db, _ := strconv.Atoi(os.Getenv("REDIS_DB"))
	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_HOST") + ":" + os.Getenv("REDIS_PORT"),
		DB:   db,
	})
	prefix := os.Getenv("REDIS_KEY_PREFIX")
	app, err := adonis.New(adonis.Config{
		AppKeys:   []string{os.Getenv("APP_KEY")},
		Driver:    os.Getenv("SESSION_DRIVER"),
		Redis:     rdb,
		KeyPrefix: prefix,
	})
	if err != nil {
		log.Fatal(err)
	}
	cache := adonis.NewCache(rdb, prefix)

	sessions, err := sql.Open("sqlite", "../../tmp/"+os.Getenv("DB_DATABASE"))
	if err != nil {
		log.Fatal(err)
	}

	load := func(r *http.Request) (*adonis.Session, error) {
		if os.Getenv("SESSION_DRIVER") != "database" {
			return app.Session(r)
		}
		id, err := app.SessionID(r)
		if err != nil {
			return nil, err
		}
		var data string
		// knex stores a Date in sqlite as epoch milliseconds.
		err = sessions.QueryRowContext(r.Context(),
			"SELECT data FROM sessions WHERE id = ? AND expires_at > ?", id, time.Now().UnixMilli()).Scan(&data)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, adonis.ErrNoSession
		} else if err != nil {
			return nil, err
		}
		return app.Decode(id, data)
	}

	// auth passes a logged-in session to the handler, checking CSRF on unsafe methods.
	auth := func(h func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			s, err := load(r)
			if err != nil && !errors.Is(err, adonis.ErrNoSession) {
				log.Print(err)
				reply(w, 500, map[string]any{"message": "Server Error"})
				return
			}
			userID, ok := "", false
			if s != nil {
				userID, ok = s.UserID()
			}
			if !ok {
				reply(w, 401, map[string]any{"lane": "go", "message": "Unauthenticated."})
				return
			}
			if !app.VerifyCSRF(r, s) {
				reply(w, 403, map[string]any{"lane": "go", "message": "Invalid CSRF token."})
				return
			}
			h(w, r, userID)
		}
	}

	mux := http.NewServeMux()
	mux.Handle("GET /__laneshift/health", adonis.Health("go"))
	mux.Handle("GET /go/whoami", auth(func(w http.ResponseWriter, _ *http.Request, user string) {
		reply(w, 200, map[string]any{"lane": "go", "userId": user})
	}))
	mux.Handle("GET /go/cache/{key}", auth(func(w http.ResponseWriter, r *http.Request, _ string) {
		var value any
		if _, err := cache.Get(r.Context(), r.PathValue("key"), &value); err != nil {
			reply(w, 500, map[string]any{"message": "Server Error"})
			return
		}
		reply(w, 200, map[string]any{"lane": "go", "value": value})
	}))
	mux.Handle("POST /go/cache/{key}", auth(func(w http.ResponseWriter, r *http.Request, _ string) {
		if err := cache.Put(r.Context(), r.PathValue("key"), r.PostFormValue("value"), 5*time.Minute); err != nil {
			reply(w, 500, map[string]any{"message": "Server Error"})
			return
		}
		reply(w, 200, map[string]any{"lane": "go", "ok": true})
	}))
	log.Fatal(http.ListenAndServe("127.0.0.1:18623", mux))
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
