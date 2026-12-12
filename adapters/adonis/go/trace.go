package adonis

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

var (
	requestIDRe   = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)
	traceparentRe = regexp.MustCompile(`^([0-9a-f]{2})-([0-9a-f]{32})-([0-9a-f]{16})-([0-9a-f]{2})(-.*)?$`)
)

// Request is the `request` capability (ARCHITECTURE.md §13): adopt or mint the request id,
// continue the trace with this lane's own span, and echo both on the response. Handlers read
// the two values from r.Header.
func Request(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Laneshift-Request-Id")
		if !requestIDRe.MatchString(id) {
			b := random(16)
			b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80 // UUID v4
			id = fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
		}
		trace, flags := hex.EncodeToString(random(16)), "01"
		if m := traceparentRe.FindStringSubmatch(r.Header.Get("Traceparent")); m != nil && m[1] != "ff" &&
			(m[1] != "00" || m[5] == "") && strings.Trim(m[2], "0") != "" && strings.Trim(m[3], "0") != "" {
			trace, flags = m[2], m[4]
		}
		parent := "00-" + trace + "-" + hex.EncodeToString(random(8)) + "-" + flags
		r.Header.Set("X-Laneshift-Request-Id", id)
		r.Header.Set("Traceparent", parent)
		w.Header().Set("X-Laneshift-Request-Id", id)
		w.Header().Set("Traceparent", parent)
		next.ServeHTTP(w, r)
	})
}

func random(n int) []byte {
	b := make([]byte, n)
	rand.Read(b) // never fails
	return b
}
