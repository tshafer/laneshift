package main

import (
	"context"
	"net/http"
	"os"
	"runtime"
	"time"
)

var bootedAt = time.Now()

// info answers GET /lane/go/info?path=/search&method=GET: this lane's own view of the stack. The route match is
// laneshift.Config.Match run in this process over the same exported config the proxy reads.
func (a *app) info(w http.ResponseWriter, r *http.Request) {
	raw := a.h.Raw()
	path, method := r.URL.Query().Get("path"), r.URL.Query().Get("method")
	if path == "" {
		path = "/search"
	}
	if method == "" {
		method = "GET"
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	lane, _ := raw.Config.Match(method, path)
	_, down, _ := raw.Maint.Data(ctx)
	flags := map[string]bool{}
	for _, n := range demoFlags {
		flags[n] = a.h.Ctx(r).Flag(n).On()
	}
	writeJSON(w, 200, map[string]any{
		"lane": "go", "runtime": runtime.Version(), "pid": os.Getpid(), "uptime_s": int(time.Since(bootedAt).Seconds()),
		"checks":      map[string]bool{"redis": raw.Redis.Ping(ctx).Err() == nil, "database": a.db.PingContext(ctx) == nil},
		"maintenance": down, "routes": len(raw.Config.Routes),
		"route_for": map[string]any{"method": method, "path": path, "lane": lane},
		// parity fields (demo/lanes/PARITY.md)
		"ok": true, "uptime_seconds": int(time.Since(bootedAt).Seconds()), "down": down, "flags": flags,
		"request_id": r.Header.Get("X-Laneshift-Request-Id"), "forwarded_for": r.Header.Get("X-Forwarded-For"), "path": r.URL.Path,
	})
}
