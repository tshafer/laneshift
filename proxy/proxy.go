package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	mrand "math/rand"
	"net/http"
	"net/http/httputil"
	"sync"
	"sync/atomic"
	"time"
)

type Proxy struct {
	cfg      atomic.Pointer[Config]
	reporter *Reporter
	logf     func(string, ...any)
	wg       sync.WaitGroup // in-flight shadow replays (for tests / graceful drain)
	// Rand returns a float in [0,1); replaceable in tests.
	Rand func() float64
}

func NewProxy(cfg *Config) *Proxy {
	p := &Proxy{reporter: &Reporter{}, logf: log.Printf, Rand: mrand.Float64}
	p.cfg.Store(cfg)
	return p
}

func (p *Proxy) SetConfig(c *Config) { p.cfg.Store(c) }

func newRequestID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cfg := p.cfg.Load()
	if r.URL.Path == "/__laneshift/health" && r.Header.Get("X-Laneshift-Lane") == "" {
		p.health(cfg, w, r)
		return
	}
	laneName, route, matched := "php", Route{}, false
	if rt, ok := cfg.Match(r.Method, r.URL.Path); ok {
		laneName, route, matched = rt.Lane, rt, true
	}
	reqID := r.Header.Get("X-Laneshift-Request-Id")
	if reqID == "" {
		reqID = newRequestID()
	}
	w.Header().Set("X-Laneshift-Request-Id", reqID)
	w.Header().Set("X-Laneshift-Lane", laneName)

	target := cfg.Lanes[laneName]
	rp := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.Host = pr.In.Host // original request unchanged
			pr.SetXForwarded()
			pr.Out.Header.Set("X-Laneshift-Lane", laneName)
			pr.Out.Header.Set("X-Laneshift-Request-Id", reqID)
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			p.logf("lane %s: %v", laneName, err)
			http.Error(w, "laneshift: lane "+laneName+" unavailable", http.StatusBadGateway)
		},
	}

	shadow := matched && route.Shadow && laneName != "php" &&
		(r.Method == http.MethodGet || r.Method == http.MethodHead) &&
		cfg.ShadowReport != "" && p.Rand() < cfg.ShadowSample
	if !shadow {
		rp.ServeHTTP(w, r)
		return
	}
	hdr := r.Header.Clone()
	cw := &capture{ResponseWriter: w}
	start := time.Now()
	rp.ServeHTTP(cw, r)
	dur := time.Since(start)
	if cw.status == 0 {
		cw.status = http.StatusOK
	}
	// r.URL / Host stay readable after the handler returns; the shadow only needs those.
	rc := r.Clone(context.Background())
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		p.runShadow(cfg, route, rc, reqID, hdr, cw, dur)
	}()
}

type laneHealth struct {
	OK     bool   `json:"ok"`
	Lane   string `json:"lane,omitempty"`
	Status int    `json:"status,omitempty"`
	Error  string `json:"error,omitempty"`
}

func (p *Proxy) health(cfg *Config, w http.ResponseWriter, r *http.Request) {
	client := &http.Client{Timeout: 2 * time.Second}
	res := map[string]laneHealth{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for name, u := range cfg.Lanes {
		wg.Add(1)
		go func(name string, base string) {
			defer wg.Done()
			h := laneHealth{}
			req, _ := http.NewRequestWithContext(r.Context(), http.MethodGet, base+"/__laneshift/health", nil)
			req.Header.Set("X-Laneshift-Lane", name)
			resp, err := client.Do(req)
			if err != nil {
				h.Error = err.Error()
			} else {
				h.Status = resp.StatusCode
				var body struct {
					OK   bool   `json:"ok"`
					Lane string `json:"lane"`
				}
				_ = json.NewDecoder(resp.Body).Decode(&body)
				resp.Body.Close()
				h.OK = resp.StatusCode == 200 && body.OK
				h.Lane = body.Lane
			}
			mu.Lock()
			res[name] = h
			mu.Unlock()
		}(name, u.String())
	}
	wg.Wait()
	all := true
	for _, h := range res {
		all = all && h.OK
	}
	w.Header().Set("Content-Type", "application/json")
	if !all {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": all, "lane": "proxy", "lanes": res})
}
