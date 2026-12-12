package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
)

// W3C Trace Context (https://www.w3.org/TR/trace-context/), version 00.
// The proxy joins an inbound trace (keeping trace-id and flags, minting its own
// span-id as the parent for the lane) or starts a new sampled one.

type traceContext struct {
	TraceID string // 32 lowercase hex
	SpanID  string // 16 lowercase hex, the proxy's span
	Parent  string // inbound parent-id, "" when the trace started here
	Flags   string // 2 hex
}

func (t traceContext) Header() string { return "00-" + t.TraceID + "-" + t.SpanID + "-" + t.Flags }

func isLowerHex(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func allZero(s string) bool { return strings.Trim(s, "0") == "" }

// parseTraceparent validates a traceparent header. Per the spec, an unknown
// version is accepted if the first four fields parse; version ff is invalid.
func parseTraceparent(h string) (traceID, parent, flags string, ok bool) {
	h = strings.TrimSpace(h)
	parts := strings.Split(h, "-")
	if len(parts) < 4 || !isLowerHex(parts[0], 2) || parts[0] == "ff" {
		return
	}
	if parts[0] == "00" && len(parts) != 4 {
		return
	}
	if !isLowerHex(parts[1], 32) || allZero(parts[1]) || !isLowerHex(parts[2], 16) || allZero(parts[2]) || !isLowerHex(parts[3], 2) {
		return
	}
	return parts[1], parts[2], parts[3], true
}

func randHex(nBytes int) string {
	for {
		b := make([]byte, nBytes)
		_, _ = rand.Read(b)
		s := hex.EncodeToString(b)
		if !allZero(s) {
			return s
		}
	}
}

func newTrace(h http.Header) traceContext {
	if id, parent, flags, ok := parseTraceparent(h.Get("Traceparent")); ok {
		return traceContext{TraceID: id, SpanID: randHex(8), Parent: parent, Flags: flags}
	}
	return traceContext{TraceID: randHex(16), SpanID: randHex(8), Flags: "01"}
}

// validRequestID accepts a client-supplied id only if it is short printable
// ASCII without spaces, so it is safe in headers and log lines.
func validRequestID(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] <= ' ' || s[i] >= 0x7f {
			return false
		}
	}
	return true
}
