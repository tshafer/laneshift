package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func readEvent(t *testing.T, br *bufio.Reader) string {
	t.Helper()
	var ev strings.Builder
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("read event: %v (got %q)", err, ev.String())
		}
		if line == "\n" {
			return ev.String()
		}
		ev.WriteString(line)
	}
}

// The lane writes one event, flushes, and then blocks. The client must see that
// event before the lane writes anything else: proof the proxy does not buffer.
func TestSSEFlushesEachEvent(t *testing.T) {
	release := make(chan struct{})
	gone := make(chan struct{})
	rust := lane("rust", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(200)
		w.(http.Flusher).Flush()
		w.Write([]byte("id: 1\ndata: first\n\n"))
		w.(http.Flusher).Flush()
		select {
		case <-release:
			w.Write([]byte("id: 2\ndata: second\n\n"))
			w.(http.Flusher).Flush()
		case <-r.Context().Done():
		}
		<-r.Context().Done() // hold open until the client goes away
		close(gone)
	})
	defer rust.Close()
	al, entries := tempAccessLog(t)
	srv, _ := newProxyServer(t, `{"path":"/events*","lane":"rust"}`, map[string]string{"rust": rust.URL}, "", func(p *Proxy) { p.AccessLog = al })

	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/events", nil)
	req.Header.Set("Accept", "text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content-type %q", ct)
	}
	if resp.Header.Get("X-Accel-Buffering") != "no" || resp.Header.Get("X-Laneshift-Lane") != "rust" {
		t.Errorf("headers: %v", resp.Header)
	}
	br := bufio.NewReader(resp.Body)
	done := make(chan string, 1)
	go func() { done <- readEvent(t, br) }()
	select {
	case ev := <-done:
		if ev != "id: 1\ndata: first\n" {
			t.Fatalf("event %q", ev)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("first event was held back by the proxy (not flushed)")
	}
	close(release)
	if ev := readEvent(t, br); ev != "id: 2\ndata: second\n" {
		t.Fatalf("second event %q", ev)
	}
	cancel() // client disconnects: the lane's request context must be cancelled
	select {
	case <-gone:
	case <-time.After(3 * time.Second):
		t.Fatal("lane was not told the client went away")
	}
	time.Sleep(100 * time.Millisecond)
	es := entries()
	if len(es) != 1 || es[0].Kind != "sse" || es[0].Status != 200 || es[0].Bytes == 0 {
		t.Errorf("access log: %+v", es)
	}
}

func TestSSEIdleTimeoutEndsStreamCleanly(t *testing.T) {
	rust := lane("rust", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte(": hello\n\n"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})
	defer rust.Close()
	srv, _ := newProxyServer(t, `{"path":"/events*","lane":"rust"}`, map[string]string{"rust": rust.URL}, "", func(p *Proxy) {
		to := DefaultTimeouts()
		to.StreamIdle = 200 * time.Millisecond
		p.SetTimeouts(to)
	})
	resp, err := http.Get(srv.URL + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	start := time.Now()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("stream should end with a clean EOF, got %v", err)
	}
	if string(b) != ": hello\n\n" || time.Since(start) > 3*time.Second {
		t.Errorf("body %q after %v", b, time.Since(start))
	}
}

func TestSSEHeartbeatsKeepStreamAlive(t *testing.T) {
	rust := lane("rust", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for i := 0; i < 6; i++ {
			w.Write([]byte(": ping\n\n"))
			w.(http.Flusher).Flush()
			time.Sleep(80 * time.Millisecond)
		}
	})
	defer rust.Close()
	srv, _ := newProxyServer(t, `{"path":"/events*","lane":"rust"}`, map[string]string{"rust": rust.URL}, "", func(p *Proxy) {
		to := DefaultTimeouts()
		to.StreamIdle = 250 * time.Millisecond // total stream (~480ms) outlives the idle limit
		p.SetTimeouts(to)
	})
	resp, err := http.Get(srv.URL + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if n := bytes.Count(b, []byte(": ping")); n != 6 {
		t.Errorf("got %d of 6 heartbeats", n)
	}
}

func TestResponseHeaderTimeoutIs504(t *testing.T) {
	rust := lane("rust", func(w http.ResponseWriter, r *http.Request) { time.Sleep(600 * time.Millisecond) })
	defer rust.Close()
	srv, _ := newProxyServer(t, `{"path":"/slow*","lane":"rust"}`, map[string]string{"rust": rust.URL}, "", func(p *Proxy) {
		to := DefaultTimeouts()
		to.ResponseHeader = 100 * time.Millisecond
		p.SetTimeouts(to)
	})
	resp, _ := get(t, srv.URL+"/slow")
	if resp.StatusCode != http.StatusGatewayTimeout {
		t.Errorf("status %d", resp.StatusCode)
	}
}

func TestShadowSkippedForSSE(t *testing.T) {
	phpHits := make(chan struct{}, 4)
	php := lane("php", func(w http.ResponseWriter, r *http.Request) { phpHits <- struct{}{} })
	defer php.Close()
	rust := lane("rust", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Write([]byte("data: x\n\n"))
	})
	defer rust.Close()
	report := t.TempDir() + "/shadow.jsonl"
	srv, p := newProxyServer(t, `{"path":"/events*","lane":"rust","shadow":true}`, map[string]string{"rust": rust.URL, "php": php.URL},
		`,"shadow":{"sample":1,"report":"`+report+`"}`, nil)
	get(t, srv.URL+"/events", "Accept", "text/event-stream")
	p.wg.Wait()
	select {
	case <-phpHits:
		t.Error("an event stream must never be replayed to PHP")
	default:
	}
}

// ---------------- WebSocket ----------------

func TestWebSocketEchoThroughProxy(t *testing.T) {
	seen := make(chan *http.Request, 1)
	gol := lane("go", wsEchoHandler(seen, "hello-from-lane"))
	defer gol.Close()
	al, entries := tempAccessLog(t)
	srv, _ := newProxyServer(t, `{"path":"/ws*","lane":"go"}`, map[string]string{"go": gol.URL}, "", func(p *Proxy) { p.AccessLog = al })

	c := wsDial(t, srv.URL, "/ws/echo?room=1", "Origin", "http://example.test", "Sec-WebSocket-Protocol", "chat")
	if c.resp.StatusCode != 101 || c.resp.Header.Get("Sec-WebSocket-Accept") != wsAccept("MDEyMzQ1Njc4OWFiY2RlZg==") {
		t.Fatalf("handshake: %v %v", c.resp.Status, c.resp.Header)
	}
	if c.resp.Header.Get("X-Laneshift-Lane") != "go" || c.resp.Header.Get("X-Laneshift-Request-Id") == "" {
		t.Errorf("laneshift headers missing on 101: %v", c.resp.Header)
	}
	// frame the lane sent immediately after the handshake may sit in the proxy's read buffer
	if op, p := c.recv(t); op != 1 || string(p) != "hello-from-lane" {
		t.Fatalf("hello frame: %d %q", op, p)
	}
	c.send(t, 1, []byte("ping-text"))
	if op, p := c.recv(t); op != 1 || string(p) != "ping-text" {
		t.Fatalf("echo: %d %q", op, p)
	}
	big := bytes.Repeat([]byte("0123456789"), 20000) // 200KB binary, multi-read
	c.send(t, 2, big)
	if op, p := c.recv(t); op != 2 || !bytes.Equal(p, big) {
		t.Fatalf("large echo mismatch: op=%d len=%d", op, len(p))
	}
	c.send(t, 9, []byte("p")) // control frame passes untouched
	if op, p := c.recv(t); op != 10 || string(p) != "p" {
		t.Fatalf("pong: %d %q", op, p)
	}
	c.send(t, 8, []byte{0x03, 0xe8}) // close handshake
	if op, _ := c.recv(t); op != 8 {
		t.Fatalf("expected close frame, got %d", op)
	}

	r := <-seen
	if r.URL.RequestURI() != "/ws/echo?room=1" || r.Host != "example.test" ||
		r.Header.Get("Origin") != "http://example.test" || r.Header.Get("Sec-WebSocket-Protocol") != "chat" ||
		r.Header.Get("X-Laneshift-Lane") != "go" || r.Header.Get("X-Laneshift-Request-Id") == "" ||
		!strings.HasPrefix(r.Header.Get("Traceparent"), "00-") || r.Header.Get("X-Forwarded-For") != "127.0.0.1" {
		t.Errorf("lane saw: uri=%s host=%s %v", r.URL.RequestURI(), r.Host, r.Header)
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(entries()) == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	es := entries()
	if len(es) != 1 || es[0].Kind != "websocket" || es[0].Status != 101 || es[0].Bytes < 200000 || es[0].Lane != "go" {
		t.Errorf("access log: %+v", es)
	}
}

func TestWebSocketRefusedUpgradeIsRelayed(t *testing.T) {
	gol := lane("go", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "nope", http.StatusUnauthorized)
	})
	defer gol.Close()
	srv, _ := newProxyServer(t, `{"path":"/ws*","lane":"go"}`, map[string]string{"go": gol.URL}, "", nil)
	c := wsDial(t, srv.URL, "/ws")
	b, _ := io.ReadAll(c.resp.Body)
	if c.resp.StatusCode != 401 || c.resp.Header.Get("WWW-Authenticate") != "Bearer" || !strings.Contains(string(b), "nope") {
		t.Errorf("%d %v %q", c.resp.StatusCode, c.resp.Header, b)
	}
}

func TestWebSocketLaneDownIs502AndHandshakeTimeoutIs504(t *testing.T) {
	srv, _ := newProxyServer(t, `{"path":"/ws*","lane":"go"}`, map[string]string{"go": "http://127.0.0.1:1"}, "", nil)
	if c := wsDial(t, srv.URL, "/ws"); c.resp.StatusCode != 502 {
		t.Errorf("down lane: %d", c.resp.StatusCode)
	}
	// a lane that accepts the TCP connection but never answers the upgrade
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	defer l.Close()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			defer c.Close()
		}
	}()
	srv2, _ := newProxyServer(t, `{"path":"/ws*","lane":"go"}`, map[string]string{"go": "http://" + l.Addr().String()}, "", func(p *Proxy) {
		to := DefaultTimeouts()
		to.Handshake = 150 * time.Millisecond
		p.SetTimeouts(to)
	})
	start := time.Now()
	if c := wsDial(t, srv2.URL, "/ws"); c.resp.StatusCode != 504 || time.Since(start) > 3*time.Second {
		t.Errorf("hung lane: %d after %v", c.resp.StatusCode, time.Since(start))
	}
}

func TestWebSocketIdleTimeoutClosesTunnel(t *testing.T) {
	gol := lane("go", wsEchoHandler(nil, ""))
	defer gol.Close()
	srv, _ := newProxyServer(t, `{"path":"/ws*","lane":"go"}`, map[string]string{"go": gol.URL}, "", func(p *Proxy) {
		to := DefaultTimeouts()
		to.StreamIdle = 250 * time.Millisecond
		p.SetTimeouts(to)
	})
	c := wsDial(t, srv.URL, "/ws")
	for i := 0; i < 4; i++ { // traffic inside the window keeps it open past the idle limit
		time.Sleep(120 * time.Millisecond)
		c.send(t, 1, []byte("keepalive"))
		if _, p := c.recv(t); string(p) != "keepalive" {
			t.Fatal("echo failed")
		}
	}
	c.conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	start := time.Now()
	if _, err := c.br.ReadByte(); err == nil || time.Since(start) > 2*time.Second {
		t.Errorf("tunnel not closed by idle timeout (err=%v after %v)", err, time.Since(start))
	}
}

func TestWebSocketClosedOnProxyShutdown(t *testing.T) {
	gol := lane("go", wsEchoHandler(nil, ""))
	defer gol.Close()
	ctx, cancel := context.WithCancel(context.Background())
	srv, _ := newProxyServer(t, `{"path":"/ws*","lane":"go"}`, map[string]string{"go": gol.URL}, "", func(p *Proxy) { p.SetBaseContext(ctx) })
	c := wsDial(t, srv.URL, "/ws")
	c.send(t, 1, []byte("x"))
	c.recv(t)
	cancel()
	c.conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.br.ReadByte(); err == nil {
		t.Error("tunnel still open after shutdown")
	} else if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Error("tunnel not closed on shutdown")
	}
}

func TestWebSocketLaneCloseClosesClient(t *testing.T) {
	gol := lane("go", func(w http.ResponseWriter, r *http.Request) {
		conn, rw, _ := http.NewResponseController(w).Hijack()
		rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + wsAccept(r.Header.Get("Sec-WebSocket-Key")) + "\r\n\r\n")
		rw.Flush()
		conn.Close() // lane drops right after the handshake
	})
	defer gol.Close()
	srv, _ := newProxyServer(t, `{"path":"/ws*","lane":"go"}`, map[string]string{"go": gol.URL}, "", nil)
	c := wsDial(t, srv.URL, "/ws")
	c.conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.br.ReadByte(); err != io.EOF && !strings.Contains(err.Error(), "reset") {
		t.Errorf("want EOF, got %v", err)
	}
}

func TestUpgradeAllowlistAndHandshakeHardening(t *testing.T) {
	seen := make(chan *http.Request, 2)
	gol := lane("go", wsEchoHandler(seen, ""))
	defer gol.Close()
	srv, _ := newProxyServer(t, `{"path":"/ws*","lane":"go"}`, map[string]string{"go": gol.URL}, "", nil)

	// h2c and other protocols are never tunnelled
	raw := func(req string) string {
		c, _ := net.Dial("tcp", strings.TrimPrefix(srv.URL, "http://"))
		defer c.Close()
		c.Write([]byte(req))
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		b, _ := io.ReadAll(c)
		return string(b)
	}
	if out := raw("GET /ws HTTP/1.1\r\nHost: x\r\nConnection: Upgrade, HTTP2-Settings\r\nUpgrade: h2c\r\nHTTP2-Settings: AAMAAABk\r\n\r\n"); !strings.HasPrefix(out, "HTTP/1.1 400") {
		t.Errorf("h2c upgrade must be refused, got %q", out)
	}
	if len(seen) != 0 {
		t.Error("lane saw a refused upgrade")
	}
	if out := raw("POST /ws HTTP/1.1\r\nHost: x\r\nConnection: Upgrade\r\nUpgrade: websocket\r\nContent-Length: 5\r\n\r\nhello"); !strings.HasPrefix(out, "HTTP/1.1 400") {
		t.Errorf("upgrade with a body must be refused, got %q", out)
	}

	// hop-by-hop headers named in Connection do not reach the lane; the upgrade is restated
	c := wsDial(t, srv.URL, "/ws", "Connection", "Upgrade, X-Secret-Hop", "X-Secret-Hop", "leak", "Keep-Alive", "timeout=5", "TE", "trailers")
	if c.resp.StatusCode != 101 {
		t.Fatal(c.resp.Status)
	}
	r := <-seen
	if r.Header.Get("X-Secret-Hop") != "" || r.Header.Get("Keep-Alive") != "" || r.Header.Get("Te") != "" ||
		!strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || !strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade") {
		t.Errorf("lane saw %v", r.Header)
	}
}

func TestLaneAnswering101WithWrongProtocolIs502(t *testing.T) {
	gol := lane("go", func(w http.ResponseWriter, r *http.Request) {
		conn, rw, _ := http.NewResponseController(w).Hijack()
		defer conn.Close()
		rw.WriteString("HTTP/1.1 101 Switching Protocols\r\nUpgrade: h2c\r\nConnection: Upgrade\r\n\r\n")
		rw.Flush()
		time.Sleep(200 * time.Millisecond)
	})
	defer gol.Close()
	srv, _ := newProxyServer(t, `{"path":"/ws*","lane":"go"}`, map[string]string{"go": gol.URL}, "", nil)
	if c := wsDial(t, srv.URL, "/ws"); c.resp.StatusCode != 502 {
		t.Errorf("got %d", c.resp.StatusCode)
	}
}
