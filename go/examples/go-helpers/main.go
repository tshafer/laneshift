// go-helpers: the go-hello lane rewritten with the helper layer (go/helpers). Same Redis, same
// Laravel state; every handler is one to three lines. Route it from Laravel with
//
//	['path' => '/hello*', 'lane' => 'go']      // config/laneshift.php
//
//	LANESHIFT_CONFIG=../storage/laneshift/config.json APP_KEY=... SESSION_DRIVER=redis \
//	REDIS_URL=redis://127.0.0.1:6379 go run ./examples/go-helpers
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/dply-io/laneshift/go/helpers"
)

type Receipt struct {
	OrderID int    `json:"order_id"`
	Email   string `json:"email"`
}

func main() {
	app := helpers.MustBoot() // LANESHIFT_CONFIG + APP_KEY + REDIS_URL + CACHE_PREFIX (+ DB_URL)

	// queue: register a typed handler, then work the "go" queue in the background
	helpers.On(app.Queue(), "send_receipt", func(ctx context.Context, r Receipt) error {
		log.Printf("receipt for order %d -> %s", r.OrderID, r.Email)
		return nil
	})
	go app.Queue().Work("go")

	mux := http.NewServeMux()

	// session + auth: who is this?
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		c := app.Ctx(r)
		id, _ := c.UserID()
		json.NewEncoder(w).Encode(map[string]any{"lane": app.Lane(), "authenticated": c.Check(), "user_id": id, "request_id": c.RequestID()})
	})

	// cache: seconds are plain ints, values are typed
	mux.HandleFunc("GET /hello/visits", func(w http.ResponseWriter, r *http.Request) {
		n, _ := app.Cache().Increment("hello:visits", 1)
		json.NewEncoder(w).Encode(map[string]any{"visits": n})
	})
	mux.HandleFunc("GET /hello/slow", func(w http.ResponseWriter, r *http.Request) {
		v, _ := helpers.Remember(app.Cache(), "hello:slow", 60, func() (string, error) { return time.Now().Format(time.RFC3339), nil })
		json.NewEncoder(w).Encode(map[string]any{"computed_at": v})
	})

	// lock: auto-released, even if the closure panics
	mux.HandleFunc("POST /hello/once", func(w http.ResponseWriter, r *http.Request) {
		_, ok, _ := helpers.LockGet(app, "hello:once", 10, func() (struct{}, error) {
			time.Sleep(200 * time.Millisecond)
			return struct{}{}, nil
		})
		json.NewEncoder(w).Encode(map[string]any{"ran": ok})
	})

	// queue: push a job any lane can pick up
	mux.HandleFunc("POST /hello/receipt", func(w http.ResponseWriter, r *http.Request) {
		id, err := app.Queue().Push("go", "send_receipt", Receipt{7, "a@example.com"}).Delay(2).Do()
		json.NewEncoder(w).Encode(map[string]any{"job": id, "error": err})
	})

	// flags + throttle + sanctum are middleware / one-liners
	mux.HandleFunc("GET /hello/beta", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"beta": app.Ctx(r).Flag("beta").On()})
	})
	mux.Handle("GET /hello/api", app.Throttle("api", 60)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.Ctx(r).Log().Info("api hit")
		w.Write([]byte("ok\n"))
	})))
	mux.Handle("GET /hello/me", app.Sanctum("read")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := app.Ctx(r)
		json.NewEncoder(w).Encode(map[string]any{"can_write": c.Can("write"), "token": c.Token().Name})
	})))

	port := os.Getenv("PORT")
	if port == "" {
		port = "7002"
	}
	// Web() = trace + maintenance + session + CSRF (419 on unsafe methods) + Ctx. Use Api() for JSON/token routes.
	srv := &http.Server{Addr: "127.0.0.1:" + port, Handler: app.Web(helpers.Except("/hello/receipt", "/hello/once"))(mux)}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		srv.Close()
		app.Close(context.Background())
	}()
	log.Printf("go-helpers lane on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
