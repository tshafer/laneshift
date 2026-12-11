package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxCapture = 1 << 20 // bodies larger than 1MiB are not diffed

// capture wraps a ResponseWriter, recording status and (bounded) body.
type capture struct {
	http.ResponseWriter
	status    int
	buf       bytes.Buffer
	truncated bool
}

func (c *capture) WriteHeader(code int) {
	if c.status == 0 {
		c.status = code
	}
	c.ResponseWriter.WriteHeader(code)
}

func (c *capture) Write(p []byte) (int, error) {
	if c.status == 0 {
		c.status = http.StatusOK
	}
	if room := maxCapture - c.buf.Len(); len(p) > room {
		c.truncated = true
		c.buf.Write(p[:room])
	} else {
		c.buf.Write(p)
	}
	return c.ResponseWriter.Write(p)
}

func (c *capture) Flush() {
	if f, ok := c.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (c *capture) Unwrap() http.ResponseWriter { return c.ResponseWriter }

// normalizeBody decodes gzip if needed and, for JSON, re-encodes with sorted keys.
func normalizeBody(body []byte, contentEncoding string) string {
	if strings.EqualFold(contentEncoding, "gzip") {
		if zr, err := gzip.NewReader(bytes.NewReader(body)); err == nil {
			if d, err := io.ReadAll(zr); err == nil {
				body = d
			}
		}
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err := dec.Decode(&v); err == nil && !dec.More() {
		if out, err := json.Marshal(v); err == nil { // map keys are sorted by encoding/json
			return string(out)
		}
	}
	return strings.TrimSpace(string(body))
}

type side struct {
	Lane   string `json:"lane"`
	Status int    `json:"status"`
	MS     int64  `json:"ms"`
}

type Report struct {
	Time         string `json:"ts"`
	RequestID    string `json:"request_id"`
	Method       string `json:"method"`
	Path         string `json:"path"`
	Query        string `json:"query,omitempty"`
	Route        string `json:"route"`
	Primary      side   `json:"primary"`
	Shadow       side   `json:"shadow"`
	StatusMatch  bool   `json:"status_match"`
	BodyMatch    *bool  `json:"body_match"`       // nil when a body was too large or the shadow failed
	LatencyDelta int64  `json:"latency_delta_ms"` // primary - shadow
	Error        string `json:"error,omitempty"`
}

type Reporter struct {
	mu sync.Mutex
}

func (r *Reporter) Append(path string, rep Report) error {
	if path == "" {
		return nil
	}
	line, err := json.Marshal(rep)
	if err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}

var shadowClient = &http.Client{
	Timeout:       30 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// runShadow replays the request against the PHP lane and compares it to the primary result.
func (p *Proxy) runShadow(cfg *Config, route Route, req *http.Request, reqID string, hdr http.Header, cap *capture, primaryDur time.Duration) {
	rep := Report{
		Time: time.Now().UTC().Format(time.RFC3339Nano), RequestID: reqID, Method: req.Method,
		Path: req.URL.Path, Query: req.URL.RawQuery, Route: route.Pattern,
		Primary: side{Lane: route.Lane, Status: cap.status, MS: primaryDur.Milliseconds()},
		Shadow:  side{Lane: "php"},
	}
	target := *cfg.Lanes["php"]
	target.Path = strings.TrimRight(target.Path, "/") + req.URL.Path
	target.RawQuery = req.URL.RawQuery
	sreq, err := http.NewRequest(req.Method, target.String(), nil)
	if err == nil {
		sreq.Header = hdr.Clone()
		sreq.Header.Del("Accept-Encoding")
		sreq.Header.Set("X-Laneshift-Lane", "php")
		sreq.Header.Set("X-Laneshift-Request-Id", reqID)
		sreq.Header.Set("X-Laneshift-Shadow", "1")
		sreq.Host = req.Host
		start := time.Now()
		var resp *http.Response
		if resp, err = shadowClient.Do(sreq); err == nil {
			body, _ := io.ReadAll(io.LimitReader(resp.Body, maxCapture+1))
			resp.Body.Close()
			rep.Shadow.Status = resp.StatusCode
			rep.Shadow.MS = time.Since(start).Milliseconds()
			rep.StatusMatch = rep.Primary.Status == rep.Shadow.Status
			if !cap.truncated && len(body) <= maxCapture {
				m := normalizeBody(cap.buf.Bytes(), cap.Header().Get("Content-Encoding")) ==
					normalizeBody(body, resp.Header.Get("Content-Encoding"))
				rep.BodyMatch = &m
			}
		}
	}
	if err != nil {
		rep.Error = err.Error()
	}
	rep.LatencyDelta = rep.Primary.MS - rep.Shadow.MS
	if err := p.reporter.Append(cfg.ShadowReport, rep); err != nil {
		p.logf("shadow report: %v", err)
	}
}
