package main

import (
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// Metrics feeds /__laneshift/stats and the console (ARCHITECTURE.md §23). Everything is in memory;
// it resets when the proxy restarts.

const (
	rateWindow = 5    // seconds averaged for rps
	latWindow  = 60   // seconds of latency samples behind p50/p95/p99
	latCap     = 4096 // samples kept per lane
)

type latSample struct {
	at int64 // unix ms
	ms float32
}

type laneM struct {
	requests uint64
	errors   uint64
	inflight int64
	secs     [rateWindow + 1]struct {
		sec     int64
		n, errs int
	}
	lat    []latSample
	latPos int
}

type routeM struct {
	hits, canaryHits, stableHits                 uint64
	cacheHit, cacheMiss, cacheBypass, cacheStale uint64
	shadowTotal, shadowDiff                      uint64
}

// Event is something worth a line in the console log.
type Event struct {
	TS     string `json:"ts"`
	Type   string `json:"type"`
	Route  string `json:"route,omitempty"`
	Detail string `json:"detail,omitempty"`
}

type Metrics struct {
	start    time.Time
	inflight atomic.Int64
	total    atomic.Uint64
	mu       sync.Mutex
	lanes    map[string]*laneM
	routes   map[string]*routeM
	events   []Event
	now      func() time.Time
}

func NewMetrics() *Metrics {
	return &Metrics{start: time.Now(), lanes: map[string]*laneM{}, routes: map[string]*routeM{}, now: time.Now}
}

func (m *Metrics) lane(name string) *laneM {
	l := m.lanes[name]
	if l == nil {
		l = &laneM{}
		m.lanes[name] = l
	}
	return l
}

func (m *Metrics) route(key string) *routeM {
	r := m.routes[key]
	if r == nil {
		r = &routeM{}
		m.routes[key] = r
	}
	return r
}

// begin marks a request in flight on lane; the returned func ends it.
func (m *Metrics) begin(lane string) func(status int, dur time.Duration, timed bool) {
	m.inflight.Add(1)
	m.mu.Lock()
	m.lane(lane).inflight++
	m.mu.Unlock()
	return func(status int, dur time.Duration, timed bool) {
		m.inflight.Add(-1)
		m.total.Add(1)
		now := m.now()
		m.mu.Lock()
		defer m.mu.Unlock()
		l := m.lane(lane)
		l.inflight--
		l.requests++
		sec := now.Unix()
		b := &l.secs[sec%int64(len(l.secs))]
		if b.sec != sec {
			*b = struct {
				sec     int64
				n, errs int
			}{sec: sec}
		}
		b.n++
		if status >= 500 {
			l.errors++
			b.errs++
		}
		if timed { // streams and tunnels would only distort the percentiles
			s := latSample{at: now.UnixMilli(), ms: float32(dur.Microseconds()) / 1000}
			if len(l.lat) < latCap {
				l.lat = append(l.lat, s)
			} else {
				l.lat[l.latPos] = s
				l.latPos = (l.latPos + 1) % latCap
			}
		}
	}
}

func (m *Metrics) hit(routeKey string, canary, isCanaryRoute bool) {
	m.mu.Lock()
	r := m.route(routeKey)
	r.hits++
	if isCanaryRoute {
		if canary {
			r.canaryHits++
		} else {
			r.stableHits++
		}
	}
	m.mu.Unlock()
}

func (m *Metrics) cache(routeKey, state string) {
	m.mu.Lock()
	r := m.route(routeKey)
	switch state {
	case "HIT":
		r.cacheHit++
	case "MISS":
		r.cacheMiss++
	case "STALE":
		r.cacheStale++
	default:
		r.cacheBypass++
	}
	m.mu.Unlock()
}

func (m *Metrics) shadow(routeKey string, diff bool) {
	m.mu.Lock()
	r := m.route(routeKey)
	r.shadowTotal++
	if diff {
		r.shadowDiff++
	}
	m.mu.Unlock()
}

func (m *Metrics) event(typ, route, detail string) {
	m.mu.Lock()
	m.events = append(m.events, Event{TS: m.now().UTC().Format(time.RFC3339), Type: typ, Route: route, Detail: detail})
	if len(m.events) > 30 {
		m.events = m.events[len(m.events)-30:]
	}
	m.mu.Unlock()
}

// ---- stats document ---------------------------------------------------------------------------

type LaneStats struct {
	RPS      float64 `json:"rps"`
	P50      float64 `json:"p50"`
	P95      float64 `json:"p95"`
	P99      float64 `json:"p99"`
	Errors   uint64  `json:"errors"`
	Inflight int64   `json:"inflight"`
	Requests uint64  `json:"requests"`
}

type RouteStats struct {
	Route          string      `json:"route"`
	Methods        []string    `json:"methods,omitempty"`
	Lane           string      `json:"lane"`
	Hits           uint64      `json:"hits"`
	Canary         *canaryView `json:"canary"`
	CacheHitRate   *float64    `json:"cache_hit_rate"`
	Cache          *CacheStats `json:"cache,omitempty"`
	ShadowDiffRate *float64    `json:"shadow_diff_rate"`
	Shadowed       uint64      `json:"shadowed"`
}

type CacheStats struct {
	Hit    uint64 `json:"hit"`
	Miss   uint64 `json:"miss"`
	Bypass uint64 `json:"bypass"`
	Stale  uint64 `json:"stale"`
}

type StatsDoc struct {
	TS       string               `json:"ts"`
	Uptime   float64              `json:"uptime"`
	Inflight int64                `json:"inflight"`
	Requests uint64               `json:"requests"`
	Lanes    map[string]LaneStats `json:"lanes"`
	Routes   []RouteStats         `json:"routes"`
	Events   []Event              `json:"events"`
}

func pct(sorted []float32, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	i := int(q*float64(len(sorted))+0.5) - 1
	if i < 0 {
		i = 0
	}
	if i >= len(sorted) {
		i = len(sorted) - 1
	}
	return float64(sorted[i])
}

func round2(v float64) float64 { return float64(int64(v*100+0.5)) / 100 }

func (p *Proxy) Stats() StatsDoc {
	cfg := p.cfg.Load()
	m := p.metrics
	now := m.now()
	doc := StatsDoc{TS: now.UTC().Format(time.RFC3339), Uptime: round2(now.Sub(m.start).Seconds()), Inflight: m.inflight.Load(),
		Requests: m.total.Load(), Lanes: map[string]LaneStats{}, Routes: []RouteStats{}, Events: []Event{}}

	m.mu.Lock()
	cut := now.Add(-latWindow * time.Second).UnixMilli()
	sec := now.Unix()
	names := map[string]bool{}
	for n := range cfg.Lanes {
		names[n] = true
	}
	for n := range m.lanes {
		names[n] = true
	}
	for n := range names {
		l := m.lane(n)
		var reqs int
		for _, b := range l.secs {
			if b.sec > sec-rateWindow && b.sec <= sec {
				reqs += b.n
			}
		}
		var vals []float32
		for _, s := range l.lat {
			if s.at >= cut {
				vals = append(vals, s.ms)
			}
		}
		sort.Slice(vals, func(i, j int) bool { return vals[i] < vals[j] })
		doc.Lanes[n] = LaneStats{RPS: round2(float64(reqs) / rateWindow), P50: round2(pct(vals, .5)), P95: round2(pct(vals, .95)),
			P99: round2(pct(vals, .99)), Errors: l.errors, Inflight: l.inflight, Requests: l.requests}
	}
	rms := map[string]routeM{}
	for k, r := range m.routes {
		rms[k] = *r
	}
	doc.Events = append(doc.Events, m.events...)
	m.mu.Unlock()

	for _, rt := range cfg.Routes {
		rm := rms[rt.Key]
		rs := RouteStats{Route: rt.Pattern, Lane: rt.Lane, Hits: rm.hits, Shadowed: rm.shadowTotal}
		for mth := range rt.Methods {
			rs.Methods = append(rs.Methods, mth)
		}
		sort.Strings(rs.Methods)
		if rt.Canary != nil {
			rs.Canary = p.canaryTracker(rt).view(rt)
			rs.Canary.CanaryReqs, rs.Canary.StableReqs = rm.canaryHits, rm.stableHits
		}
		if rt.Cache != nil {
			rs.Cache = &CacheStats{Hit: rm.cacheHit, Miss: rm.cacheMiss, Bypass: rm.cacheBypass, Stale: rm.cacheStale}
			if d := rm.cacheHit + rm.cacheMiss + rm.cacheStale; d > 0 {
				v := round2(float64(rm.cacheHit) / float64(d))
				rs.CacheHitRate = &v
			}
		}
		if rm.shadowTotal > 0 {
			v := round2(float64(rm.shadowDiff) / float64(rm.shadowTotal))
			rs.ShadowDiffRate = &v
		}
		doc.Routes = append(doc.Routes, rs)
	}
	return doc
}
