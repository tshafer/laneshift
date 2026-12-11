package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
)

// rawConfig mirrors storage/laneshift/config.json (export of config/laneshift.php).
type rawConfig struct {
	Lanes map[string]struct {
		URL string `json:"url"`
	} `json:"lanes"`
	Routes []struct {
		Path    string   `json:"path"`
		Lane    string   `json:"lane"`
		Methods []string `json:"methods"`
		Shadow  bool     `json:"shadow"`
	} `json:"routes"`
	Shadow *struct {
		Sample *float64 `json:"sample"`
		Report string   `json:"report"`
	} `json:"shadow"`
}

type Route struct {
	Pattern string
	re      *regexp.Regexp
	Lane    string
	Methods map[string]bool // empty = any
	Shadow  bool
}

type Config struct {
	Lanes        map[string]*url.URL // includes "php"
	Routes       []Route
	ShadowSample float64
	ShadowReport string
	hash         [32]byte
}

const defaultShadowSample = 0.1

// globToRegexp: `*` matches any characters including `/`; everything else is literal.
func globToRegexp(glob string) *regexp.Regexp {
	parts := strings.Split(glob, "*")
	for i, p := range parts {
		parts[i] = regexp.QuoteMeta(p)
	}
	return regexp.MustCompile("^" + strings.Join(parts, ".*") + "$")
}

func parseLaneURL(name, raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("lane %q has invalid url %q", name, raw)
	}
	return u, nil
}

// ParseConfig validates and compiles config JSON. phpDefault is used when the
// config does not define lanes.php.
func ParseConfig(data []byte, phpDefault string) (*Config, error) {
	var rc rawConfig
	if err := json.Unmarshal(data, &rc); err != nil {
		return nil, fmt.Errorf("config json: %w", err)
	}
	c := &Config{Lanes: map[string]*url.URL{}, ShadowSample: defaultShadowSample, hash: sha256.Sum256(data)}
	for name, l := range rc.Lanes {
		u, err := parseLaneURL(name, l.URL)
		if err != nil {
			return nil, err
		}
		c.Lanes[name] = u
	}
	if _, ok := c.Lanes["php"]; !ok {
		u, err := parseLaneURL("php", phpDefault)
		if err != nil {
			return nil, err
		}
		c.Lanes["php"] = u
	}
	for i, r := range rc.Routes {
		if r.Path == "" || !strings.HasPrefix(r.Path, "/") && !strings.HasPrefix(r.Path, "*") {
			return nil, fmt.Errorf("route %d: path %q must start with / or *", i, r.Path)
		}
		if _, ok := c.Lanes[r.Lane]; !ok {
			return nil, fmt.Errorf("route %d (%s): unknown lane %q", i, r.Path, r.Lane)
		}
		rt := Route{Pattern: r.Path, re: globToRegexp(r.Path), Lane: r.Lane, Shadow: r.Shadow, Methods: map[string]bool{}}
		for _, m := range r.Methods {
			rt.Methods[strings.ToUpper(m)] = true
		}
		c.Routes = append(c.Routes, rt)
	}
	if rc.Shadow != nil {
		if s := rc.Shadow.Sample; s != nil {
			if *s < 0 || *s > 1 {
				return nil, fmt.Errorf("shadow.sample %v out of range 0..1", *s)
			}
			c.ShadowSample = *s
		}
		c.ShadowReport = rc.Shadow.Report
	}
	return c, nil
}

func LoadConfig(path, phpDefault string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseConfig(data, phpDefault)
}

// Match returns the first matching route; ok=false means PHP fallback.
func (c *Config) Match(method, path string) (Route, bool) {
	for _, r := range c.Routes {
		if len(r.Methods) > 0 && !r.Methods[strings.ToUpper(method)] {
			continue
		}
		if r.re.MatchString(path) {
			return r, true
		}
	}
	return Route{}, false
}
