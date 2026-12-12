package main

// Canary state for the canary pages: the Redis hash the proxy reads (ARCHITECTURE §21), same shape as
// LaneParityController::canaryState/canaryAct and Laneshift\Canary.

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type canaryRoute struct {
	Path    string         `json:"path"`
	Methods []string       `json:"methods"`
	Canary  map[string]any `json:"canary"`
}

// findCanary is the canary route `path` names, or the first one when path is empty. It reads the exported
// config itself: laneshift.Route does not carry the canary option.
func findCanary(path string) *canaryRoute {
	var cfg struct {
		Routes []canaryRoute `json:"routes"`
	}
	b, err := os.ReadFile(configPath())
	if err != nil || json.Unmarshal(b, &cfg) != nil {
		return nil
	}
	for i := range cfg.Routes {
		if cfg.Routes[i].Canary != nil && (path == "" || cfg.Routes[i].Path == path) {
			return &cfg.Routes[i]
		}
	}
	return nil
}

func (p *parity) canaryKey(r *canaryRoute) string {
	sum := md5.Sum([]byte(strings.ToUpper(strings.Join(r.Methods, ",")) + "|" + r.Path))
	return p.h.Cache().Prefix() + "laneshift:canary:" + hex.EncodeToString(sum[:])
}

// stamp reads a hash timestamp: PHP writes unix seconds, the proxy's rollback writes RFC 3339.
func stamp(v string) any {
	if n, err := strconv.ParseInt(v, 10, 64); err == nil {
		return n
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t.Unix()
	}
	return nil
}

func (p *parity) canaryReply(w http.ResponseWriter, r *http.Request, route *canaryRoute) {
	key := p.canaryKey(route)
	h, err := p.h.Raw().Redis.HGetAll(r.Context(), key).Result()
	if err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	cfg := route.Canary
	live := map[string]any{"percent": nil, "rolled_back_at": stamp(h["rolled_back_at"]), "reason": nil, "updated_at": stamp(h["updated_at"])}
	effective, _ := cfg["percent"].(float64)
	if v, err := strconv.Atoi(h["percent"]); err == nil {
		live["percent"], effective = v, float64(v)
	}
	if h["reason"] != "" {
		live["reason"] = h["reason"]
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "path": route.Path, "key": key, "config": cfg, "live": live, "effective": int(effective)})
}

func (p *parity) canaryState(w http.ResponseWriter, r *http.Request) {
	route := findCanary(r.URL.Query().Get("path"))
	if route == nil {
		writeJSON(w, 404, map[string]any{"lane": "go", "error": "no such canary route"})
		return
	}
	p.canaryReply(w, r, route)
}

// canaryAct is set | promote | rollback, exactly what Laneshift\Canary writes.
func (p *parity) canaryAct(w http.ResponseWriter, r *http.Request) {
	action := r.PathValue("action")
	var in struct {
		Path    string   `json:"path"`
		Percent *float64 `json:"percent"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	route := findCanary(in.Path)
	if route == nil || (action != "set" && action != "promote" && action != "rollback") {
		writeJSON(w, 404, map[string]any{"lane": "go", "error": "no such canary route"})
		return
	}
	percent := 0
	switch action {
	case "set":
		if in.Percent == nil || *in.Percent < 0 || *in.Percent > 100 {
			writeJSON(w, 422, map[string]any{"lane": "go", "error": "percent must be 0-100"})
			return
		}
		percent = int(*in.Percent)
	case "promote":
		percent = 100
	}
	key, rdb, now := p.canaryKey(route), p.h.Raw().Redis, time.Now().Unix()
	var err error
	if action == "rollback" {
		err = rdb.HSet(r.Context(), key, "percent", 0, "rolled_back_at", now, "reason", "manual", "updated_at", now).Err()
	} else if err = rdb.HSet(r.Context(), key, "percent", percent, "updated_at", now).Err(); err == nil {
		err = rdb.HDel(r.Context(), key, "rolled_back_at", "reason").Err() // a manual set re-arms a rolled-back canary
	}
	if err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	p.canaryReply(w, r, route)
}
