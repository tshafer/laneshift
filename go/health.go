package laneshift

import (
	"bytes"
	"encoding/json"
	"net/http"
)

// HealthPath is the path every lane must serve.
const HealthPath = "/__laneshift/health"

// Health answers `{"ok":true,"lane":"<lane>"}` for the doctor and the proxy.
func Health(lane string) http.Handler {
	body, _ := json.Marshal(map[string]any{"ok": true, "lane": lane})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})
}

// MountHealth registers the health endpoint on a mux.
func MountHealth(mux *http.ServeMux, lane string) {
	mux.Handle(HealthPath, Health(lane))
}

func bytesReader(b []byte) *bytes.Reader { return bytes.NewReader(b) }
