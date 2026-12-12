// Server-rendered demo pages for the Go lane: /lane/go/<path> mirrors the PHP and Rust pages.
package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	laneshift "github.com/tshafer/laneshift/go"
	"laneshift-demo-go/models"
)

//go:embed templates/*.html
var tplFS embed.FS

const lanePrefix = "/lane/go"

type navLink struct {
	Href, Label string
	Current     bool
}

// pageData is what every template receives.
type pageData struct {
	Title, CSRF, Email, Path string
	Nav                      []navLink
	Products                 []productView
	Pager                    pager
	Product                  productView
	Released                 string
	Lines                    []cartLine
}

// URL keeps a link inside this lane's prefix.
func (pageData) URL(p string) string { return lanePrefix + p }

type productView struct {
	models.Product
	TagList []string
}

type cartLine struct {
	Product productView
	Qty     int64
}

type pageLink struct {
	N       int
	Href    string
	Current bool
}

type pager struct {
	Last       int
	Prev, Next string
	Pages      []pageLink
}

// navItems is the shared layout nav; prefixed marks the pages every lane renders.
var navItems = []struct {
	href, label string
	prefixed    bool
}{
	{"/shop", "Shop", true}, {"/cart", "Cart", true}, {"/demo/routes", "Route map", false}, {"/demo/search", "Search", false},
	{"/demo/export", "Export", false}, {"/demo/session", "Session", false}, {"/demo/cache", "Cache", false}, {"/demo/queue", "Queues", false},
	{"/demo/models", "Models", false}, {"/demo/shadow", "Shadow", false}, {"/demo/ops", "Ops", false}, {"/demo/edge", "Edge", false},
	{"/demo/bench", "Bench", false}, {"/demo/doctor", "Doctor", false}, {"/site/", "Site", false}, {"/docs/", "Docs", false},
}

type renderer struct {
	*app
	pages map[string]*template.Template
}

func newRenderer(a *app) (*renderer, error) {
	r := &renderer{app: a, pages: map[string]*template.Template{}}
	for _, name := range []string{"shop_index", "shop_show", "cart"} {
		t, err := template.New("layout").ParseFS(tplFS, "templates/layout.html", "templates/"+name+".html")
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

// render executes the template into a buffer first so Server-Timing covers the whole render
// (queries + templates) and is sent before the body. Nothing here is cached.
func (r *renderer) render(w http.ResponseWriter, req *http.Request, start time.Time, name string, d *pageData, status int) {
	r.fill(req, d)
	var buf bytes.Buffer
	if err := r.pages[name].ExecuteTemplate(&buf, "layout", d); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("X-Served-By", "go")
	h.Set("Cache-Control", "no-store")
	h.Set("Server-Timing", fmt.Sprintf("render;dur=%.2f", float64(time.Since(start).Microseconds())/1000))
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

// fill adds what the layout needs: CSRF token, the logged-in user and the nav.
func (r *renderer) fill(req *http.Request, d *pageData) {
	d.Path = strings.TrimPrefix(req.URL.Path, lanePrefix)
	if s := laneshift.FromContext(req.Context()); s != nil {
		d.CSRF = s.CSRFToken
		if id, ok := s.UserIDInt(); ok {
			var email string
			if r.db.QueryRowContext(req.Context(), `SELECT email FROM users WHERE id = ?`, id).Scan(&email) == nil {
				d.Email = email
			}
		}
	}
	for _, n := range navItems {
		href := n.href
		if n.prefixed {
			href = lanePrefix + href
		}
		cur := strings.Trim(n.href, "/") != "" && strings.HasPrefix(strings.Trim(d.Path, "/"), strings.Trim(n.href, "/"))
		d.Nav = append(d.Nav, navLink{Href: href, Label: n.label, Current: cur})
	}
}

func view(p models.Product) productView {
	var tags []string
	_ = jsonUnmarshal(p.Tags, &tags)
	return productView{Product: p, TagList: tags}
}

const perPage = 12

func (r *renderer) shopIndex(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	tag := req.URL.Query().Get("tag")
	where, args := "", []any{}
	if tag != "" {
		// Laravel: where tags like '%"<tag>"%' (LIKE wildcards in the tag are not escaped there either)
		where, args = "WHERE tags LIKE ? ", append(args, `%"`+tag+`"%`)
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
	ps, err := r.products(req.Context(), where+"ORDER BY name LIMIT ? OFFSET ?", append(args, perPage, (page-1)*perPage)...)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	d := &pageData{Title: "Shop", Pager: makePager(req, total, page)}
	for _, p := range ps {
		d.Products = append(d.Products, view(p))
	}
	r.render(w, req, start, "shop_index", d, 200)
}

// makePager mirrors Laravel's paginate(12)->withQueryString() links, kept under the lane prefix.
func makePager(req *http.Request, total, page int) pager {
	last := (total + perPage - 1) / perPage
	if last < 1 {
		last = 1
	}
	link := func(n int) string {
		q := url.Values{}
		for k, v := range req.URL.Query() {
			q[k] = v
		}
		q.Set("page", strconv.Itoa(n))
		return req.URL.Path + "?" + q.Encode()
	}
	pg := pager{Last: last}
	if page > 1 {
		pg.Prev = link(page - 1)
	}
	if page < last {
		pg.Next = link(page + 1)
	}
	for n := 1; n <= last; n++ {
		pg.Pages = append(pg.Pages, pageLink{N: n, Href: link(n), Current: n == page})
	}
	return pg
}

func (r *renderer) shopShow(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	ps, err := r.products(req.Context(), "WHERE slug = ? LIMIT 1", req.PathValue("slug"))
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if len(ps) == 0 {
		r.render(w, req, start, "shop_show", &pageData{Title: "Not found"}, 404)
		return
	}
	p := ps[0]
	r.render(w, req, start, "shop_show", &pageData{Title: p.Name, Product: view(p), Released: p.ReleasedAt.Format("Jan 2, 2006")}, 200)
}

func (r *renderer) cart(w http.ResponseWriter, req *http.Request) {
	start := time.Now()
	d := &pageData{Title: "Cart"}
	if s := laneshift.FromContext(req.Context()); s != nil {
		if c, ok := s.Get("cart"); ok {
			if arr, ok := c.(*laneshift.Array); ok {
				var ids []any
				qty := map[int64]int64{}
				for i, k := range arr.Keys {
					id, _ := toInt(k)
					q, _ := toInt(arr.Values[i])
					qty[id] = q
					ids = append(ids, id)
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
