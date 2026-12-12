package main

import (
	"net/http"
	"sync/atomic"
)

// Round 3, proxy feature 21: the canary endpoint with an induced failure switch.

var (
	canaryFailing atomic.Bool
)

func (a *app) proxyDemoRoutes(mux *http.ServeMux) {
	// Canary lane for /demo/canary-live/hit (PHP is the stable lane). When "failing" it answers 500s, which
	// the proxy counts against the canary and rolls back on.
	mux.HandleFunc("GET /demo/canary-live/hit", func(w http.ResponseWriter, r *http.Request) {
		if canaryFailing.Load() {
			writeJSON(w, 500, map[string]any{"lane": "go", "ok": false, "error": "induced failure"})
			return
		}
		writeJSON(w, 200, map[string]any{"lane": "go", "ok": true})
	})
	mux.HandleFunc("GET /lane/go/canary/failing", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"lane": "go", "failing": canaryFailing.Load()})
	})
	mux.HandleFunc("POST /lane/go/canary/failing", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Laneshift-Demo") != "1" {
			http.Error(w, "missing X-Laneshift-Demo header", http.StatusForbidden)
			return
		}
		canaryFailing.Store(r.URL.Query().Get("on") == "1")
		writeJSON(w, 200, map[string]any{"lane": "go", "failing": canaryFailing.Load()})
	})
}
