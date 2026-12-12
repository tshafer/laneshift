package main

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strings"
)

// rawConfig mirrors storage/laneshift/config.json (export of config/laneshift.php).
type rawConfig struct {
	Lanes map[string]struct {
		URL string `json:"url"`
	} `json:"lanes"`
	Routes []struct {
		Path    string     `json:"path"`
		Lane    string     `json:"lane"`
		Methods []string   `json:"methods"`
		Shadow  bool       `json:"shadow"`
		Limit   *RateLimit `json:"rate_limit"`
		Canary  *Canary    `json:"canary"`
		Cache   *CacheCfg  `json:"cache"`
	} `json:"routes"`
	FallbackLane     string `json:"fallback_lane"`
	FallbackFailover string `json:"fallback_failover"`
	Shadow           *struct {
		Sample *float64 `json:"sample"`
		Report string   `json:"report"`
	} `json:"shadow"`
	RateLimit *struct {
		Redis   string     `json:"redis"`
		Prefix  *string    `json:"prefix"`
		Default *RateLimit `json:"default"`
	} `json:"rate_limit"`
	Console *struct {
		Token string `json:"token"`
	} `json:"console"`
	AllowForceLane bool `json:"allow_force_lane"`
}

type Route struct {
	Pattern string
	re      *regexp.Regexp
	Lane    string
	Methods map[string]bool // empty = any
	Shadow  bool
	Pinned  string     // non-empty: matched a pin (pins.go), always php
	Limit   *RateLimit // nil = inherit RateLimitDefault
	Canary  *Canary    // ARCHITECTURE.md §21
	Cache   *CacheCfg  // ARCHITECTURE.md §22
	Key     string     // md5("<METHODS>|<path>"): canary state key and metrics id
}

type Config struct {
	Lanes        map[string]*url.URL // includes "php"
	Routes       []Route
	Pins         []Pin // §30, built-ins + exported
	ShadowSample float64
	// Fallback lane (§29): serves every request no route matches. Failover "php" retries failed GET/HEAD there.
	FallbackLane, FallbackFailover string
	ShadowReport                   string
	// Edge rate limit (ARCHITECTURE.md §11). Redis/Prefix may also come from
	// --redis/--cache-prefix (or REDIS_URL/CACHE_PREFIX), which win over the file.
	RateLimitRedis   string
	RateLimitPrefix  *string
	RateLimitDefault *RateLimit
	AllowForceLane   bool   // §31: honour X-Laneshift-Force-Lane from loopback peers (dev/test only)
	ConsoleToken     string // §23: when set, the console needs `Authorization: Bearer <token>`
	hash             [32]byte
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
	c := &Config{Lanes: map[string]*url.URL{}, ShadowSample: defaultShadowSample, Pins: parsePins(data), hash: sha256.Sum256(data)}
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
	if c.FallbackLane = rc.FallbackLane; c.FallbackLane == "" {
		c.FallbackLane = "php"
	}
	if _, ok := c.Lanes[c.FallbackLane]; !ok {
		return nil, fmt.Errorf("fallback_lane: unknown lane %q", c.FallbackLane)
	}
	if c.FallbackFailover = rc.FallbackFailover; c.FallbackFailover != "" && c.FallbackFailover != "php" {
		return nil, fmt.Errorf("fallback_failover: must be php or empty, got %q", c.FallbackFailover)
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
		if r.Limit != nil {
			if !r.Limit.valid() {
				return nil, fmt.Errorf("route %d (%s): rate_limit needs max > 0 and window > 0", i, r.Path)
			}
			rt.Limit = r.Limit
		}
		var ms []string
		for m := range rt.Methods {
			ms = append(ms, m)
		}
		sort.Strings(ms)
		sum := md5.Sum([]byte(strings.Join(ms, ",") + "|" + r.Path))
		rt.Key = hex.EncodeToString(sum[:])
		if r.Canary != nil {
			if err := r.Canary.validate(c.Lanes, r.Lane); err != nil {
				return nil, fmt.Errorf("route %d (%s): canary: %w", i, r.Path, err)
			}
			rt.Canary = r.Canary
		}
		if r.Cache != nil {
			if err := r.Cache.validate(); err != nil {
				return nil, fmt.Errorf("route %d (%s): cache: %w", i, r.Path, err)
			}
			rt.Cache = r.Cache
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
	if rl := rc.RateLimit; rl != nil {
		if rl.Default != nil && !rl.Default.valid() {
			return nil, fmt.Errorf("rate_limit.default needs max > 0 and window > 0")
		}
		c.RateLimitRedis, c.RateLimitPrefix, c.RateLimitDefault = rl.Redis, rl.Prefix, rl.Default
	}
	c.AllowForceLane = rc.AllowForceLane
	if rc.Console != nil {
		c.ConsoleToken = rc.Console.Token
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
