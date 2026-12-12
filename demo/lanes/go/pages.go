package main

// Fallback lane pages (ARCHITECTURE §29). Serves what `php artisan demo:export-pages` rendered (same Blade, same bytes,
// four sentinels filled in per request) plus static pass-through of public/demo, site/dist and the docs build, so with
// "Serve everything with: go" the pages that can leave PHP do. Everything else is pinned to PHP in config/laneshift.php.

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	laneshift "github.com/dply-io/laneshift/go"
)

type pageSet struct{ Guest, User string }

type staticRule struct {
	Exact, File, Prefix, Dir, Index string
	Docs                            bool
}

type manifest struct {
	Pages  map[string]pageSet `json:"pages"`
	Static []staticRule       `json:"static"`
}

type pages struct {
	a    *app
	dir  string
	lane string
	mu   sync.Mutex
	mt   time.Time
	m    *manifest
}

func newPages(a *app) *pages {
	return &pages{a: a, dir: os.Getenv("LANESHIFT_PAGES"), lane: "go"}
}

// method-less pattern: "GET /" would conflict with the health route's method-less one
func (p *pages) routes(mux *http.ServeMux) { mux.HandleFunc("/", p.serve) }

// manifest is re-read when the file changes, so `demo:export-pages` needs no lane restart.
func (p *pages) load() *manifest {
	p.mu.Lock()
	defer p.mu.Unlock()
	st, err := os.Stat(filepath.Join(p.dir, "manifest.json"))
	if err != nil {
		return nil
	}
	if p.m == nil || !st.ModTime().Equal(p.mt) {
		var m manifest
		b, err := os.ReadFile(filepath.Join(p.dir, "manifest.json"))
		if err != nil || json.Unmarshal(b, &m) != nil {
			return p.m
		}
		p.m, p.mt = &m, st.ModTime()
	}
	return p.m
}

var contentTypes = map[string]string{".css": "text/css", ".js": "text/javascript", ".mjs": "text/javascript", ".svg": "image/svg+xml",
	".html": "text/html; charset=UTF-8", ".json": "application/json", ".woff2": "font/woff2", ".png": "image/png", ".ico": "image/x-icon",
	".txt": "text/plain", ".xml": "application/xml", ".jpg": "image/jpeg", ".webp": "image/webp", ".map": "application/json"}

// bladeEscape is htmlspecialchars(ENT_QUOTES) the way Blade's {{ }} writes it.
var bladeEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// fill substitutes the export sentinels. email == "" means guest (the guest variant has no sentinel but the token and lane).
func fill(html, lane, csrf, uid, email string) string {
	return strings.NewReplacer("__LS_CSRF__", bladeEscape.Replace(csrf), "__LS_EMAIL__", bladeEscape.Replace(email),
		"__LS_UID__", bladeEscape.Replace(uid), "__LS_LANE__", lane).Replace(html)
}

func (p *pages) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Served-By", p.lane)
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	m := p.load()
	if m == nil {
		http.Error(w, "fallback lane has no exported pages ("+p.dir+"): run php artisan demo:export-pages", http.StatusServiceUnavailable)
		return
	}
	path := r.URL.Path
	if path == "/demo/contracts/data" {
		p.contractsData(w, r)
		return
	}
	if set, ok := m.Pages[path]; ok {
		p.page(w, r, set)
		return
	}
	for _, s := range m.Static {
		if s.Exact != "" && s.Exact == path {
			serveFile(w, r, s.File)
			return
		}
		if s.Prefix == "" || !strings.HasPrefix(path, s.Prefix) {
			continue
		}
		if f := resolve(s, strings.TrimPrefix(path, s.Prefix)); f != "" {
			serveFile(w, r, f)
			return
		}
	}
	http.NotFound(w, r)
}

func (p *pages) page(w http.ResponseWriter, r *http.Request, set pageSet) {
	sess := laneshift.FromContext(r.Context())
	if sess == nil && r.URL.Query().Get("booted") != "1" {
		// no Laravel session yet, so no CSRF token: PHP mints one, then sends the visitor back (?booted=1 stops loops)
		http.Redirect(w, r, "/lane/boot?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
		return
	}
	html, err := p.render(r, set)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=UTF-8")
	h.Set("Cache-Control", "no-cache, private")
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write([]byte(html))
	}
}

// contractsData serves the JSON PHP produced for this op at export time (demo:export-pages). Whitelisted op names only.
func (p *pages) contractsData(w http.ResponseWriter, r *http.Request) {
	op := r.URL.Query().Get("op")
	switch op {
	case "":
		op = "billing.invoice.find"
	case "billing.invoice.find", "billing.invoice.list", "billing.invoice.create":
	default:
		http.NotFound(w, r)
		return
	}
	serveFile(w, r, filepath.Join(p.dir, "contracts."+op+".json"))
}

// resolve maps the rest of the URL path to a file under the rule's dir, or "" (never outside dir).
func resolve(s staticRule, rel string) string {
	clean := strings.TrimPrefix(filepath.Clean("/"+rel), "/")
	cands := []string{clean}
	switch {
	case s.Docs:
		cands = []string{clean, clean + ".html", filepath.Join(clean, "index.html")}
	case s.Index != "" && clean == "":
		cands = []string{s.Index}
	}
	for _, c := range cands {
		f := filepath.Join(s.Dir, c)
		if st, err := os.Stat(f); err == nil && st.Mode().IsRegular() {
			return f
		}
	}
	return ""
}

// cacheControl is the policy all three lanes use: Vite/VitePress output has content hashes in its names; everything else
// revalidates, so switching lane and reloading really reaches the new lane.
func cacheControl(path string) string {
	for _, p := range []string{"/assets/", "/docs/assets/", "/build/assets/"} {
		if strings.HasPrefix(path, p) {
			return "public, max-age=31536000, immutable"
		}
	}
	return "no-cache, public"
}

func serveFile(w http.ResponseWriter, r *http.Request, file string) {
	f, err := os.Open(file)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	w.Header().Set("Cache-Control", cacheControl(r.URL.Path))
	if ct, ok := contentTypes[strings.ToLower(filepath.Ext(file))]; ok {
		w.Header().Set("Content-Type", ct)
	}
	http.ServeContent(w, r, file, st.ModTime(), f)
}

// render fills one exported page for this visitor: guest or user variant, CSRF token, email, lane.
func (p *pages) render(r *http.Request, set pageSet) (string, error) {
	sess := laneshift.FromContext(r.Context())
	file, csrf, uid, email := set.Guest, "", "", ""
	if sess != nil {
		csrf = sess.CSRFToken
		if sess.Authenticated() {
			if err := p.a.db.QueryRowContext(r.Context(), "SELECT email FROM users WHERE id = ?", sess.UserID).Scan(&email); err == nil {
				file, uid = set.User, sess.UserID
			}
		}
	}
	b, err := os.ReadFile(filepath.Join(p.dir, file))
	if err != nil {
		return "", err
	}
	return fill(string(b), p.lane, csrf, uid, email), nil
}
