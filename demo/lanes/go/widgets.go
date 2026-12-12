package main

// Docs widgets: the Go side of the Inertia echo (PHP: demo/app/Http/Controllers/Widgets/InertiaWidget.php) and the fallback probe.

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	laneshift "github.com/dply-io/laneshift/go"
)

const widgetVersion = "b2c1d4e5f60718293a4b5c6d7e8f9012"

type widgetInertiaIn struct {
	Method  string            `json:"method"`
	URI     string            `json:"uri"`
	Headers map[string]string `json:"headers"`
	Session struct {
		Errors       laneshift.ErrorBags `json:"errors"`
		Flash        map[string]any      `json:"flash"`
		ClearHistory bool                `json:"clear_history"`
	} `json:"session"`
	Respond struct {
		Redirect string `json:"redirect"`
		Location string `json:"location"`
		Empty    bool   `json:"empty"`
	} `json:"respond"`
	EncryptHistory bool `json:"encrypt_history"`
	Attribute      bool `json:"attribute"`
}

func widgetProps() *laneshift.InertiaProps {
	v := func(x any) func() any { return func() any { return x } }
	return laneshift.NewInertiaProps().
		Set("users", laneshift.InertiaLazy(v([]any{map[string]any{"id": 1, "name": "Ann"}, map[string]any{"id": 2, "name": "Bo"}}))).
		Set("title", "Users").
		Set("filters", laneshift.InertiaObject(laneshift.NewInertiaProps().Set("q", "").Set("page", 1))).
		Set("stats", laneshift.InertiaOptional(v(map[string]any{"total": 2}))).
		Set("revenue", laneshift.InertiaDefer(v(1200), "slow")).
		Set("notice", laneshift.InertiaAlways("always-on")).
		Set("feed", laneshift.InertiaMerge([]any{1, 2, 3})).
		Set("plans", laneshift.InertiaOnce(v([]any{"free", "pro"})).As("plans-key"))
}

func widgetInertia(w http.ResponseWriter, r *http.Request) {
	var in widgetInertiaIn
	if err := json.NewDecoder(io.LimitReader(r.Body, 16<<10)).Decode(&in); err != nil || in.URI == "" || in.URI[0] != '/' {
		writeJSON(w, 422, map[string]any{"lane": "go", "error": "expected {method, uri, headers, ...}"})
		return
	}
	cfg := laneshift.InertiaConfig{Version: widgetVersion, EncryptHistory: in.EncryptHistory,
		Share: func(*laneshift.InertiaRequest, *laneshift.Session) *laneshift.InertiaProps {
			return laneshift.NewInertiaProps().Set("auth", laneshift.InertiaObject(laneshift.NewInertiaProps().
				Set("user", laneshift.InertiaLazy(func() any { return map[string]any{"id": 7, "name": "Demo"} }))))
		}}
	if in.Attribute {
		cfg.PageMode = laneshift.PageAttribute
	}
	var e *laneshift.Inertia
	cfg.RootView = func(pageJSON string, _ *laneshift.InertiaPage) string {
		return "<!DOCTYPE html>\n<html lang=\"en\">\n<head><meta charset=\"utf-8\"><title>Inertia</title></head>\n<body>\n" + e.Tag(pageJSON) + "</body>\n</html>\n"
	}
	e = laneshift.NewInertia(cfg)
	req := laneshift.NewInertiaRequestParts(in.Method, in.URI, in.Headers)
	req.Origin = "http://localhost"
	s := in.Session
	req.WithSession(&laneshift.SessionState{Errors: s.Errors, Flash: s.Flash, ClearHistory: s.ClearHistory})

	var res *laneshift.InertiaResponse
	switch {
	case in.Respond.Redirect != "":
		res = e.Redirect(req, in.Respond.Redirect)
	case in.Respond.Location != "":
		res = e.Location(in.Respond.Location, req)
	case in.Respond.Empty:
		res = &laneshift.InertiaResponse{Status: 200, Headers: http.Header{"Content-Type": {"text/html; charset=utf-8"}}}
	default:
		res = e.Render(req, "Users/Index", widgetProps())
	}
	res = e.Finish(req, res)
	headers := map[string]string{}
	for k := range res.Headers {
		headers[strings.ToLower(k)] = res.Headers.Get(k)
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "status": res.Status, "headers": headers, "body": res.Body})
}

// /demo/widgets/probe is matched by no route: the fallback lane answers. ?down=1 fails it, so the proxy retries on PHP.
func widgetProbe(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("down") == "1" {
		writeJSON(w, 503, map[string]any{"lane": "go", "ok": false, "error": "induced failure"})
		return
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "ok": true})
}
