package main

import (
	"encoding/json"
	"net/http"
	"regexp"
	"testing"
	"time"
)

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }

func TestParseTraceparent(t *testing.T) {
	good := "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	if id, parent, fl, ok := parseTraceparent(good); !ok || id != "4bf92f3577b34da6a3ce929d0e0e4736" || parent != "00f067aa0ba902b7" || fl != "01" {
		t.Fatalf("good header rejected: %v %v %v %v", id, parent, fl, ok)
	}
	for _, bad := range []string{"", "garbage", "ff-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
		"00-00000000000000000000000000000000-00f067aa0ba902b7-01", "00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01",
		"00-4BF92F3577B34DA6A3CE929D0E0E4736-00f067aa0ba902b7-01", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7",
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-extra"} {
		if _, _, _, ok := parseTraceparent(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
	// future versions may carry extra fields
	if _, _, _, ok := parseTraceparent("01-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-more"); !ok {
		t.Error("future version with extra fields should parse")
	}
}

func TestTracePropagationAndAccessLog(t *testing.T) {
	seen := make(chan http.Header, 4)
	rust := lane("rust", func(w http.ResponseWriter, r *http.Request) { seen <- r.Header.Clone(); w.Write([]byte("hi")) })
	defer rust.Close()
	al, entries := tempAccessLog(t)
	srv, _ := newProxyServer(t, `{"path":"/search*","lane":"rust"}`, map[string]string{"rust": rust.URL}, "", func(p *Proxy) { p.AccessLog = al })

	// 1. nothing inbound: proxy mints id + trace and the lane receives them
	resp, _ := get(t, srv.URL+"/search?q=secret-term")
	h := <-seen
	tp := regexp.MustCompile(`^00-([0-9a-f]{32})-([0-9a-f]{16})-01$`).FindStringSubmatch(h.Get("Traceparent"))
	if tp == nil {
		t.Fatalf("lane saw traceparent %q", h.Get("Traceparent"))
	}
	if h.Get("X-Laneshift-Request-Id") == "" || resp.Header.Get("X-Laneshift-Request-Id") != h.Get("X-Laneshift-Request-Id") {
		t.Errorf("request id not shared: lane=%q resp=%q", h.Get("X-Laneshift-Request-Id"), resp.Header.Get("X-Laneshift-Request-Id"))
	}
	if resp.Header.Get("X-Laneshift-Trace-Id") != tp[1] {
		t.Errorf("response trace id %q != %q", resp.Header.Get("X-Laneshift-Trace-Id"), tp[1])
	}

	// 2. inbound traceparent + request id + tracestate: trace id and flags kept, new span, tracestate untouched
	in := "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-00"
	get(t, srv.URL+"/search", "Traceparent", in, "Tracestate", "vendor=1", "X-Laneshift-Request-Id", "client-req-42")
	h = <-seen
	if got := h.Get("Traceparent"); got == in || got[:36] != in[:36] || got[len(got)-2:] != "00" {
		t.Errorf("expected same trace id and flags with new span, got %q", got)
	}
	if h.Get("Tracestate") != "vendor=1" || h.Get("X-Laneshift-Request-Id") != "client-req-42" {
		t.Errorf("tracestate/request id not propagated: %v", h)
	}

	// 3. hostile request id and garbage traceparent are replaced, not forwarded
	get(t, srv.URL+"/search", "Traceparent", "nope", "X-Laneshift-Request-Id", "bad id with spaces")
	h = <-seen
	if h.Get("X-Laneshift-Request-Id") == "bad id with spaces" || !regexp.MustCompile(`^00-[0-9a-f]{32}-[0-9a-f]{16}-01$`).MatchString(h.Get("Traceparent")) {
		t.Errorf("unsafe inputs leaked: %v", h)
	}

	// 4. access log: one JSON line per request, with the same ids, query redacted
	time.Sleep(50 * time.Millisecond)
	es := entries()
	if len(es) != 3 {
		t.Fatalf("want 3 access log lines, got %d", len(es))
	}
	e := es[0]
	if e.TraceID != tp[1] || e.RequestID != resp.Header.Get("X-Laneshift-Request-Id") || e.Lane != "rust" || e.Route != "/search*" ||
		e.Status != 200 || e.Bytes != 2 || e.Method != "GET" || e.Path != "/search" || e.Kind != "http" || e.DurationMS <= 0 {
		t.Errorf("entry: %+v", e)
	}
	if e.SpanID != tp[2] {
		t.Errorf("logged span %q is not the span sent to the lane %q", e.SpanID, tp[2])
	}
	if e.Query == "" || e.Query == "q=secret-term" {
		t.Errorf("query not redacted: %q", e.Query)
	}
	if es[1].TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" || es[1].ParentSpan != "00f067aa0ba902b7" || es[1].RequestID != "client-req-42" {
		t.Errorf("joined trace not logged: %+v", es[1])
	}
}

func TestAccessLogRecords502AndPHPFallback(t *testing.T) {
	al, entries := tempAccessLog(t)
	srv, _ := newProxyServer(t, `{"path":"/search*","lane":"rust"}`, map[string]string{"rust": "http://127.0.0.1:1", "php": "http://127.0.0.1:1"}, "", func(p *Proxy) { p.AccessLog = al })
	resp, _ := get(t, srv.URL+"/search")
	if resp.StatusCode != 502 {
		t.Fatal(resp.StatusCode)
	}
	get(t, srv.URL+"/shop")
	es := entries()
	if len(es) != 2 || es[0].Status != 502 || es[0].Error == "" || es[1].Lane != "php" || es[1].Route != "" {
		t.Errorf("%+v", es)
	}
}
