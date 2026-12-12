package main

import "net/http"

const forceLaneHeader = "X-Laneshift-Force-Lane"

// forcedLane implements ARCHITECTURE §31 "Forced lane": with allow_force_lane on and a loopback TCP peer, the header
// picks php or a configured lane directly. The header is always stripped so lanes never see it.
func forcedLane(cfg *Config, r *http.Request) string {
	v := r.Header.Get(forceLaneHeader)
	r.Header.Del(forceLaneHeader)
	if v == "" || !cfg.AllowForceLane {
		return ""
	}
	// A local TLS terminator or reverse proxy makes every visitor look like loopback; those add forwarding
	// headers, so fail closed (same rule as the console without a token).
	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "Forwarded", "X-Real-Ip"} {
		if r.Header.Get(h) != "" {
			return ""
		}
	}
	if !isLoopback(r) {
		return ""
	}
	if _, ok := cfg.Lanes[v]; !ok {
		return ""
	}
	return v
}
