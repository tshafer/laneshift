package main

// Streaming endpoints of the Go lane: Server-Sent Events, a WebSocket echo, and
// /ping. They exist so the proxy's passthrough (flushing, upgrade, request id and
// traceparent propagation) can be seen end to end from demo/resources/views/demo/edge.blade.php.
//
// The WebSocket server is intentionally tiny (RFC 6455 handshake plus text, ping,
// close frames, no extensions) to keep this module free of extra dependencies.

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (a *app) ping(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]any{"lane": "go", "pong": true, "request_id": r.Header.Get("X-Laneshift-Request-Id"),
		"traceparent": r.Header.Get("Traceparent"), "forwarded_for": r.Header.Get("X-Forwarded-For")})
}

func intParam(r *http.Request, name string, def, lo, hi int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(name))
	if err != nil {
		return def
	}
	return max(lo, min(n, hi))
}

// sse sends `count` events, one every `interval` ms, flushing after each.
func (a *app) sse(w http.ResponseWriter, r *http.Request) {
	count, every := intParam(r, "count", 8, 1, 60), time.Duration(intParam(r, "interval", 500, 50, 5000))*time.Millisecond
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", 500)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Served-By", "go")
	w.WriteHeader(200)
	fl.Flush()
	t := time.NewTicker(every)
	defer t.Stop()
	for i := 1; i <= count; i++ {
		select {
		case <-r.Context().Done():
			return
		case <-t.C:
		}
		b, _ := json.Marshal(map[string]any{"lane": "go", "n": i, "of": count, "at": time.Now().UnixMilli(), "request_id": r.Header.Get("X-Laneshift-Request-Id")})
		fmt.Fprintf(w, "id: %d\nevent: tick\ndata: %s\n\n", i, b)
		fl.Flush()
	}
	fmt.Fprint(w, "event: done\ndata: {}\n\n")
	fl.Flush()
}

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func wsWrite(w io.Writer, op byte, p []byte) error {
	hdr := []byte{0x80 | op}
	switch n := len(p); {
	case n < 126:
		hdr = append(hdr, byte(n))
	case n < 65536:
		hdr = append(hdr, 126, byte(n>>8), byte(n))
	default:
		hdr = binary.BigEndian.AppendUint64(append(hdr, 127), uint64(n))
	}
	_, err := w.Write(append(hdr, p...))
	return err
}

func wsRead(r *bufio.Reader) (op byte, p []byte, err error) {
	h := make([]byte, 2)
	if _, err = io.ReadFull(r, h); err != nil {
		return
	}
	if h[0]&0x80 == 0 || h[0]&0x0f == 0 {
		return 0, nil, fmt.Errorf("fragmented frames not supported by this demo server")
	}
	op, n := h[0]&0x0f, uint64(h[1]&0x7f)
	if n == 126 {
		b := make([]byte, 2)
		if _, err = io.ReadFull(r, b); err != nil {
			return
		}
		n = uint64(binary.BigEndian.Uint16(b))
	} else if n == 127 {
		b := make([]byte, 8)
		if _, err = io.ReadFull(r, b); err != nil {
			return
		}
		n = binary.BigEndian.Uint64(b)
	}
	if n > 1<<20 {
		return 0, nil, fmt.Errorf("frame too large")
	}
	var key [4]byte
	if h[1]&0x80 != 0 {
		if _, err = io.ReadFull(r, key[:]); err != nil {
			return
		}
	}
	p = make([]byte, n)
	if _, err = io.ReadFull(r, p); err != nil {
		return
	}
	if h[1]&0x80 != 0 {
		for i := range p {
			p[i] ^= key[i%4]
		}
	}
	return
}

// ws greets, then echoes every text frame wrapped in JSON that names the lane.
func (a *app) ws(w http.ResponseWriter, r *http.Request) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") || r.Header.Get("Sec-WebSocket-Key") == "" {
		writeJSON(w, 426, map[string]any{"lane": "go", "error": "WebSocket upgrade required"})
		return
	}
	conn, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer conn.Close()
	sum := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + wsGUID))
	fmt.Fprintf(rw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\nX-Served-By: go\r\n\r\n",
		base64.StdEncoding.EncodeToString(sum[:]))
	if rw.Flush() != nil {
		return
	}
	msg := func(v map[string]any) []byte { v["lane"] = "go"; b, _ := json.Marshal(v); return b }
	wsWrite(conn, 1, msg(map[string]any{"hello": true, "request_id": r.Header.Get("X-Laneshift-Request-Id"), "traceparent": r.Header.Get("Traceparent")}))
	for n := 1; ; n++ {
		op, p, err := wsRead(rw.Reader)
		if err != nil {
			return
		}
		switch op {
		case 8:
			wsWrite(conn, 8, p)
			return
		case 9:
			wsWrite(conn, 10, p)
		case 1:
			if wsWrite(conn, 1, msg(map[string]any{"echo": string(p), "n": n, "at": time.Now().UnixMilli()})) != nil {
				return
			}
		}
	}
}
