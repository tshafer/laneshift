// Server-rendered demo pages for the Go lane: /lane/go/<path> mirrors the PHP and Rust pages.
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	laneshift "github.com/dply-io/laneshift/go"
	"laneshift-demo-go/models"
)

//go:embed templates/*.html
var tplFS embed.FS

const lanePrefix = "/lane/go"

type navLink struct {
	Href, Label string
	Current     bool
}

type pill struct {
	Lane, Href string
	Current    bool
}

// pageData is what every template receives.
type pageData struct {
	Lane, P, Title, CSRF, Email string
	Nav                         []navLink
	Switch                      string // canonical path+query without prefix; "" = page is not switchable
	Pills                       []pill
	Tag, Q                      string
	Page, Last                  int
	PrevHref, NextHref          string
	Products                    []productView
	Product                     productView
	Released                    string
	Lines                       []cartLine
}

type productView struct {
	models.Product
	TagList []string
}

type cartLine struct {
	Product productView
	Qty     int64
}

type renderer struct {
	*app
	pages map[string]*template.Template
}

// canon builds the query string like the PHP Lane::query: fixed order tag, q, page; empty values and page 1 dropped,
// PHP urlencode (space = +, ~ = %7E).
func canon(tag, q string, page int) string {
	var out []string
	enc := func(v string) string { return strings.ReplaceAll(url.QueryEscape(v), "~", "%7E") }
	if tag != "" {
		out = append(out, "tag="+enc(tag))
	}
	if q != "" {
		out = append(out, "q="+enc(q))
	}
	if page > 1 {
		out = append(out, "page="+strconv.Itoa(page))
	}
	if len(out) == 0 {
		return ""
	}
	return "?" + strings.Join(out, "&")
}

func newRenderer(a *app) (*renderer, error) {
	r := &renderer{app: a, pages: map[string]*template.Template{}}
	for _, name := range []string{"shop_index", "shop_show", "cart"} {
		t, err := template.New("layout").Funcs(template.FuncMap{"canon": canon}).ParseFS(tplFS, "templates/layout.html", "templates/"+name+".html")
		if err != nil {
			return nil, err
		}
		r.pages[name] = t
	}
	return r, nil
}

func (r *renderer) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET "+lanePrefix+"/shop", r.shopIndex)
	mux.HandleFunc("GET "+lanePrefix+"/shop/{slug}", r.shopShow)
	mux.HandleFunc("GET "+lanePrefix+"/cart", r.cart)
}

// entities makes html/template's escapes byte-identical to Blade's e(): " -> &quot;, ' -> &#039;, and + is not escaped.
var entities = strings.NewReplacer("&#34;", "&quot;", "&#39;", "&#039;", "&#43;", "+")

// boot sends a visitor without a session to PHP, which creates one and comes back with booted=1 (render-pages.md).
// It reports whether it answered.
func boot(w http.ResponseWriter, req *http.Request) bool {
	if laneshift.FromContext(req.Context()) != nil || req.URL.Query().Get("booted") == "1" {
		return false
	}
	http.Redirect(w, req, "/lane/boot?next="+url.QueryEscape(req.URL.RequestURI()), http.StatusFound)
	return true
}

// render executes the template into a buffer first so Server-Timing covers the whole render
// (queries + templates) and is sent before the body. Nothing here is cached.
func (r *renderer) render(w http.ResponseWriter, req *http.Request, start time.Time, name string, d *pageData, status int) {
	r.fill(req, d)
	var buf bytes.Buffer
	if err := r.pages[name].ExecuteTemplate(&buf, "layout", d); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	body := entities.Replace(buf.String())
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=UTF-8")
	h.Set("X-Served-By", "go")
	h.Set("Cache-Control", "no-store")
	h.Set("Server-Timing", fmt.Sprintf("render;dur=%.2f", float64(time.Since(start).Microseconds())/1000))
	w.WriteHeader(status)
	io.WriteString(w, body)
}

// fill adds what the layout needs: CSRF token, the logged-in user, cart count, nav and the lane pills.
func (r *renderer) fill(req *http.Request, d *pageData) {
	d.Lane, d.P = "go", lanePrefix
	var cartN int64
	if s := laneshift.FromContext(req.Context()); s != nil {
		d.CSRF = s.CSRFToken
		if id, ok := s.UserIDInt(); ok {
			var email string
			if r.db.QueryRowContext(req.Context(), `SELECT email FROM users WHERE id = ?`, id).Scan(&email) == nil {
				d.Email = email
			}
		}
		for _, l := range cartOf(s) {
			cartN += l.qty
		}
	}
	cart := "Cart"
	if cartN > 0 {
		cart += fmt.Sprintf(" (%d)", cartN)
	}
	cur := strings.TrimPrefix(req.URL.Path, "/")
	for _, n := range []struct{ href, label string }{
		{lanePrefix + "/shop", "Shop"}, {lanePrefix + "/cart", cart},
		{"/demo/routes", "Route map"},
		{"/demo/search", "Search"},
		{"/demo/export", "Export"},
		{"/demo/session", "Session"},
		{"/demo/cache", "Cache"},
		{"/demo/queue", "Queues"},
		{"/demo/models", "Models"},
		{"/demo/shadow", "Shadow"},
		{"/demo/ops", "Ops"},
		{"/demo/edge", "Edge"},
		{"/demo/canary", "Canary"},
		{"/demo/rcache", "Resp. cache"},
		{"/demo/console", "Console"},
		{"/demo/canary-live", "Live canary"},
		{"/demo/bench", "Bench"},
		{"/demo/storage", "Storage"},
		{"/demo/doctor", "Doctor"},
		{"/site/", "Site"},
		{"/docs/", "Docs"},
		{"/demo/signed-rust", "Signed URLs (Rust)"},
		{"/demo/crypt-rust", "Crypt+Hash (Rust)"},
		{"/demo/validation-rust", "Validation (Rust)"},
		{"/demo/resources-rust", "Resources (Rust)"},
		{"/demo/rust-storage", "Files (rust)"},
		{"/demo/rust-broadcast", "Push (rust)"},
		{"/demo/signed", "Signed"},
		{"/demo/crypt", "Crypt"},
		{"/demo/validation", "Validation"},
		{"/demo/resources", "Pagination"},
		{"/demo/inertia", "Inertia"},
		{"/demo/livewire", "Livewire"},
	} {
		t := strings.Trim(n.href, "/")
		d.Nav = append(d.Nav, navLink{Href: n.href, Label: n.label, Current: t != "" && strings.HasPrefix(cur, t)})
	}
	if d.Switch != "" {
		for _, l := range []string{"php", "rust", "go"} {
			d.Pills = append(d.Pills, pill{Lane: l, Href: "/lane/" + l + d.Switch, Current: l == "go"})
		}
	}
}

func view(p models.Product) productView {
	var tags []string
	_ = json.Unmarshal(p.Tags, &tags)
	if f, err := strconv.ParseFloat(p.Price, 64); err == nil {
		p.Price = strconv.FormatFloat(f, 'f', 2, 64) // "12.50", always two decimals
	}
	return productView{Product: p, TagList: tags}
}

const perPage = 12

func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (r *renderer) shopIndex(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	if boot(w, req) {
		return
	}
	tag, q := req.URL.Query().Get("tag"), req.URL.Query().Get("q")
	var conds []string
	var args []any
	if tag != "" {
		// Laravel: where tags like '%"<tag>"%' (LIKE wildcards in the tag are not escaped there either)
		conds, args = append(conds, "tags LIKE ?"), append(args, `%"`+tag+`"%`)
	}
	if q != "" {
		like := "%" + likeEscape(q) + "%"
		conds, args = append(conds, `(name LIKE ? ESCAPE '\' OR description LIKE ? ESCAPE '\')`), append(args, like, like)
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ") + " "
	}
	var total int
	if err := r.db.QueryRowContext(req.Context(), `SELECT COUNT(*) FROM products `+where, args...).Scan(&total); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	page, _ := strconv.Atoi(req.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	last := max(1, (total+perPage-1)/perPage)
	ps, err := r.products(req.Context(), where+"ORDER BY name LIMIT ? OFFSET ?", append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	d := &pageData{Title: "Shop", Tag: tag, Q: q, Page: page, Last: last,
		Switch:   "/shop" + canon(tag, q, page),
		PrevHref: lanePrefix + "/shop" + canon(tag, q, page-1), NextHref: lanePrefix + "/shop" + canon(tag, q, page+1)}
	for _, p := range ps {
		d.Products = append(d.Products, view(p))
	}
	r.render(w, req, start, "shop_index", d, 200)
}

func (r *renderer) shopShow(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	if boot(w, req) {
		return
	}
	ps, err := r.products(req.Context(), "WHERE slug = ? LIMIT 1", req.PathValue("slug"))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if len(ps) == 0 {
		http.NotFound(w, req)
		return
	}
	p := ps[0]
	qv := req.URL.Query()
	page, _ := strconv.Atoi(qv.Get("page"))
	r.render(w, req, start, "shop_show", &pageData{Title: p.Name, Product: view(p), Released: p.ReleasedAt.UTC().Format("Jan 2, 2006"),
		Switch: "/shop/" + p.Slug + canon(qv.Get("tag"), qv.Get("q"), page)}, 200)
}

type cartEntry struct{ id, qty int64 }

// cartOf decodes the session cart; PHP serializes {id: qty} as a list when ids are sequential, so keys may be ints or strings.
func cartOf(s *laneshift.Session) []cartEntry {
	c, ok := s.Get("cart")
	if !ok {
		return nil
	}
	arr, ok := c.(*laneshift.Array)
	if !ok {
		return nil
	}
	var out []cartEntry
	for i, k := range arr.Keys {
		id, _ := toInt(k)
		q, _ := toInt(arr.Values[i])
		out = append(out, cartEntry{id, q})
	}
	return out
}

func (r *renderer) cart(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	if boot(w, req) {
		return
	}
	d := &pageData{Title: "Cart", Switch: "/cart"}
	if s := laneshift.FromContext(req.Context()); s != nil {
		entries := cartOf(s)
		qty := map[int64]int64{}
		var ids []any
		for _, e := range entries {
			qty[e.id] = e.qty
			ids = append(ids, e.id)
		}
		if len(ids) > 0 {
			ps, err := r.products(req.Context(), "WHERE id IN ("+strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")+") ORDER BY id", ids...)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			for _, p := range ps {
				d.Lines = append(d.Lines, cartLine{Product: view(p), Qty: qty[p.ID]})
			}
		}
	}
	r.render(w, req, start, "cart", d, 200)
}

func toInt(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case float64:
		return int64(n), true
	case string:
		i, err := strconv.ParseInt(n, 10, 64)
		return i, err == nil
	}
	return 0, false
}
