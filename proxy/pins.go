package main

import (
	"encoding/json"
	"regexp"
	"strings"
)

// Pins (ARCHITECTURE.md §30): paths that are always served by the origin (the host app). They win over the
// route map, canary, shadowing and the fallback lane, because Livewire components are
// PHP objects a lane cannot run.

type Pin struct {
	Pattern string
	re      *regexp.Regexp
	Methods map[string]bool // empty = any
	Reason  string
}

// builtinPins are always active, merged with the exported `pins`.
var builtinPins = []string{
	"/livewire*/update", "/livewire*/upload-file", "/livewire*/preview-file/*",
	"/livewire*/livewire.js", "/livewire*/livewire.min.js", "/livewire*/livewire.min.js.map", "/livewire*/livewire.csp.min.js",
}

func builtinPinList() []Pin {
	out := make([]Pin, 0, len(builtinPins))
	for _, g := range builtinPins {
		out = append(out, Pin{Pattern: g, re: globToRegexp(g), Reason: "livewire"})
	}
	return out
}

// parsePins reads the optional top-level "pins" array; malformed entries are ignored
// (the built-ins still hold), so a bad export can never unpin Livewire.
func parsePins(data []byte) []Pin {
	pins := builtinPinList()
	var raw struct {
		Pins []struct {
			Path    string   `json:"path"`
			Methods []string `json:"methods"`
			Reason  string   `json:"reason"`
		} `json:"pins"`
	}
	if json.Unmarshal(data, &raw) != nil {
		return pins
	}
	for _, p := range raw.Pins {
		if !strings.HasPrefix(p.Path, "/") {
			continue
		}
		pin := Pin{Pattern: p.Path, re: globToRegexp(p.Path), Methods: map[string]bool{}, Reason: p.Reason}
		if pin.Reason == "" {
			pin.Reason = "livewire"
		}
		for _, m := range p.Methods {
			pin.Methods[strings.ToUpper(m)] = true
		}
		pins = append(pins, pin)
	}
	return pins
}

// MatchPinned returns an origin route for a pinned request, else the normal route match.
func (c *Config) MatchPinned(method, path string) (Route, bool) {
	for _, p := range c.Pins {
		if (len(p.Methods) == 0 || p.Methods[strings.ToUpper(method)]) && p.re.MatchString(path) {
			pinned := Route{Pattern: p.Pattern, Lane: c.Origin, Pinned: p.Reason}
			if rt, ok := c.Match(method, path); ok { // the hidden rule's rate limit still applies (§30)
				pinned.Limit = rt.Limit
			}
			return pinned, true
		}
	}
	return c.Match(method, path)
}
