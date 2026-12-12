// go-hello: a minimal laneshift Go lane. Route it from Laravel with
//
//	['path' => '/hello*', 'lane' => 'go']      // config/laneshift.php
//
// and run it next to the app:  LANESHIFT_CONFIG=../storage/laneshift/config.json \
// APP_KEY=... SESSION_DRIVER=redis REDIS_URL=redis://127.0.0.1:6379 go run ./examples/go-hello
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	laneshift "github.com/dply-io/laneshift/go"
)

func main() {
	cfg, err := laneshift.LoadConfig("")
	if err != nil {
		log.Fatal(err)
	}
	rdb, err := cfg.NewRedis()
	if err != nil {
		log.Fatal(err)
	}
	sessions, err := laneshift.NewSessionManager(cfg, rdb, nil) // pass a *sql.DB for SESSION_DRIVER=database
	if err != nil {
		log.Fatal(err)
	}
	cache := laneshift.NewCacheFromConfig(rdb, cfg)
	queue := laneshift.NewQueue(cfg, rdb, nil, "go")

	mux := http.NewServeMux()
	laneshift.MountHealth(mux, "go")

	// GET /hello — shows the Laravel user, counts hits in the shared cache.
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		who := "guest"
		if s := laneshift.FromContext(r.Context()); s != nil && s.Authenticated() {
			who = "user " + s.UserID
		}
		hits, _ := cache.Increment(r.Context(), "go-hello:hits", 1)
		w.Header().Set("Content-Type", "text/plain")
		fmt.Fprintf(w, "hello %s from the go lane (hit #%d)\n", who, hits)
	})

	// POST /hello/jobs — CSRF-protected, auth-only; queues a job for this lane.
	mux.Handle("POST /hello/jobs", laneshift.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s := laneshift.FromContext(r.Context())
		ok, err := cache.WithLock(r.Context(), "go-hello:enqueue:"+s.UserID, 5*time.Second, func() error {
			_, err := queue.Push(r.Context(), "lanes", "HelloJob", "hello.greet", map[string]any{"user": s.UserID}, 0)
			return err
		})
		switch {
		case err != nil:
			http.Error(w, err.Error(), 500)
		case !ok:
			http.Error(w, "already enqueuing", http.StatusConflict)
		default:
			w.WriteHeader(http.StatusAccepted)
		}
	})))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go queue.Work(ctx, "lanes", func(ctx context.Context, j *laneshift.Job) error {
		var args struct{ User string }
		if err := j.Decode(&args); err != nil {
			return err
		}
		b, _ := json.Marshal(args)
		log.Printf("job %s (%s) attempt %d: %s", j.UUID, j.Handler, j.Attempts, b)
		return nil
	})

	addr := os.Getenv("LANE_ADDR")
	if addr == "" {
		addr = "127.0.0.1:7002"
	}
	srv := &http.Server{Addr: addr, Handler: sessions.Middleware(sessions.CSRFMiddleware(mux))}
	go func() { <-ctx.Done(); srv.Shutdown(context.Background()) }()
	log.Printf("go lane listening on %s", addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
