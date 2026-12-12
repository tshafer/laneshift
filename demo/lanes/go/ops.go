package main

// Maintenance mode (`php artisan down`) and shared feature flags for the demo's Go lane.
// Same code the `laneshift:make:lane go` scaffold ships; see ARCHITECTURE.md sections 11 and 12.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

// ---- maintenance mode: storage/framework/down written by `php artisan down` ----

type downFile struct {
	Except   []string `json:"except"`
	Redirect string   `json:"redirect"`
	Retry    int      `json:"retry"`
	Refresh  int      `json:"refresh"`
	Status   int      `json:"status"`
	Template string   `json:"template"`
}

func readDown() *downFile {
	raw, err := os.ReadFile(env("LANESHIFT_DOWN_FILE", "storage/framework/down"))
	if err != nil {
		return nil
	}
	d := &downFile{}
	json.Unmarshal(raw, d)
	return d
}

func isDown() bool { return readDown() != nil }

func maintenance(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d := readDown()
		if d == nil || r.URL.Path == "/__laneshift/health" {
			next.ServeHTTP(w, r)
			return
		}
		p := strings.Trim(r.URL.Path, "/")
		if p == "" {
			p = "/"
		}
		for _, e := range d.Except {
			e = strings.Trim(e, "/")
			if e == "" {
				e = "/"
			}
			if regexp.MustCompile("^" + strings.ReplaceAll(regexp.QuoteMeta(e), `\*`, ".*") + "$").MatchString(p) {
				next.ServeHTTP(w, r)
				return
			}
		}
		if d.Redirect != "" && strings.Trim(d.Redirect, "/") != strings.Trim(r.URL.Path, "/") {
			http.Redirect(w, r, d.Redirect, http.StatusFound)
			return
		}
		if d.Retry > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(d.Retry))
		}
		if d.Refresh > 0 {
			w.Header().Set("Refresh", strconv.Itoa(d.Refresh))
		}
		status := d.Status
		if status == 0 {
			status = 503
		}
		w.Header().Set("X-Served-By", "go")
		if d.Template != "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(status)
			fmt.Fprint(w, d.Template)
		} else if strings.Contains(r.Header.Get("Accept"), "json") {
			writeJSON(w, status, map[string]string{"message": "Service Unavailable"})
		} else {
			w.WriteHeader(status)
			fmt.Fprint(w, "Service Unavailable")
		}
	})
}

// ---- feature flags: Redis HASH <prefix>laneshift:flags, field = name, value = JSON ----

// flagEnabled is true for any truthy JSON value; a missing flag is off.
func flagEnabled(redisURL, prefix, name string) (bool, error) {
	raw, found, err := hget(redisURL, prefix+"laneshift:flags", name)
	if err != nil || !found {
		return false, err
	}
	var v any
	if json.Unmarshal([]byte(raw), &v) != nil {
		return false, nil
	}
	switch t := v.(type) {
	case nil:
		return false, nil
	case bool:
		return t, nil
	case float64:
		return t != 0, nil
	case string:
		return t != "", nil
	}
	return true, nil
}

// hget is a tiny RESP client (AUTH + SELECT + HGET) so the scaffold needs no dependencies.
// ponytail: no TLS (rediss://) and one connection per call; swap in go-redis or github.com/tshafer/laneshift/go.
func hget(redisURL, key, field string) (string, bool, error) {
	if redisURL == "" {
		return "", false, fmt.Errorf("no redis url (REDIS_URL or redis.url in the exported config)")
	}
	u, err := url.Parse(redisURL)
	if err != nil {
		return "", false, err
	}
	host := u.Host
	if u.Port() == "" {
		host = net.JoinHostPort(u.Hostname(), "6379")
	}
	conn, err := net.DialTimeout("tcp", host, time.Second)
	if err != nil {
		return "", false, err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	rd := bufio.NewReader(conn)
	do := func(args ...string) (string, bool, error) {
		fmt.Fprintf(conn, "*%d\r\n", len(args))
		for _, a := range args {
			fmt.Fprintf(conn, "$%d\r\n%s\r\n", len(a), a)
		}
		line, err := rd.ReadString('\n')
		if err != nil {
			return "", false, err
		}
		line = strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(line, "-"):
			return "", false, fmt.Errorf("redis: %s", line[1:])
		case line == "$-1":
			return "", false, nil
		case strings.HasPrefix(line, "$"):
			n, _ := strconv.Atoi(line[1:])
			buf := make([]byte, n+2)
			if _, err := readFull(rd, buf); err != nil {
				return "", false, err
			}
			return string(buf[:n]), true, nil
		}
		return line[1:], true, nil
	}
	if pw, ok := u.User.Password(); ok {
		if _, _, err := do("AUTH", pw); err != nil {
			return "", false, err
		}
	}
	if db := strings.Trim(u.Path, "/"); db != "" {
		if _, _, err := do("SELECT", db); err != nil {
			return "", false, err
		}
	}
	return do("HGET", key, field)
}

func readFull(rd *bufio.Reader, buf []byte) (int, error) {
	n := 0
	for n < len(buf) {
		m, err := rd.Read(buf[n:])
		n += m
		if err != nil {
			return n, err
		}
	}
	return n, nil
}
