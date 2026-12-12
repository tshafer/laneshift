package main

// Lane-parity endpoints (ws15): the same request/response shapes the Rust lane and PHP serve, so every demo
// page can run in the go lane. search/api-v2 mirror main.rs::search/api_products; rcache mirrors
// Round3Controller::catalog/updateProduct; info is the lane-visible probe for console/ops/doctor/routes/livewire.

import (
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	laneshift "github.com/dply-io/laneshift/go"
)

var started = time.Now()

type parity struct {
	*round2
	rc *laneshift.ResponseCache
}

// find = PHP searchRows: name/description LIKE, ordered by name, limit clamped to 1..100.
func (a *app) find(r *http.Request, q string, limit int) ([]map[string]any, error) {
	like := "%" + strings.NewReplacer(`%`, `\%`, `_`, `\_`).Replace(q) + "%"
	if limit < 1 {
		limit = 1
	} else if limit > 100 {
		limit = 100
	}
	ps, err := a.products(r.Context(), `WHERE name LIKE ? ESCAPE '\' OR description LIKE ? ESCAPE '\' ORDER BY name LIMIT ?`, like, like, limit)
	out := make([]map[string]any, 0, len(ps))
	for _, p := range ps {
		out = append(out, map[string]any{"id": p.ID, "name": p.Name, "slug": p.Slug, "price": p.Price, "stock": p.Stock, "featured": p.Featured, "tags": p.Tags, "released": p.ReleasedAt.Format("2006-01-02")})
	}
	return out, err
}

func (a *app) search(w http.ResponseWriter, r *http.Request) {
	t := time.Now()
	q := r.URL.Query().Get("q")
	limit := 20
	if n, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil {
		limit = n
	}
	rows, err := a.find(r, q, limit)
	if err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "q": q, "ms": float64(time.Since(t).Microseconds()) / 1000, "count": len(rows), "results": rows})
}

// apiProducts is the shadowed route: no "lane" field, so the diff against PHP compares only data.
func (a *app) apiProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := a.find(r, r.URL.Query().Get("q"), 10)
	if err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"count": len(rows), "data": rows})
}

func (p *parity) catalog(w http.ResponseWriter, r *http.Request) {
	ps, err := p.products(r.Context(), "ORDER BY id LIMIT 4")
	if err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	out := make([]map[string]any, 0, len(ps))
	for _, x := range ps {
		out = append(out, map[string]any{"id": x.ID, "name": x.Name, "price": x.Price})
	}
	laneshift.SetCacheTags(w.Header(), "products")
	writeJSON(w, 200, map[string]any{"lane": "go", "generated_at": time.Now().Format("15:04:05.000"), "products": out})
}

// updateProduct = Round3Controller::updateProduct: price + 1, then drop every cached response tagged `products`.
func (p *parity) updateProduct(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	if id == 0 {
		p.db.QueryRowContext(r.Context(), "SELECT MIN(id) FROM products").Scan(&id)
	}
	res, err := p.db.ExecContext(r.Context(), "UPDATE products SET price = price + 1 WHERE id = ?", id)
	if err != nil {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		writeJSON(w, 404, map[string]any{"lane": "go", "error": "no such product"})
		return
	}
	ps, _ := p.products(r.Context(), "WHERE id = ?", id)
	removed, err := p.rc.ForgetTag(r.Context(), "products")
	if err != nil || len(ps) == 0 {
		writeJSON(w, 500, map[string]any{"lane": "go", "error": "forget failed"})
		return
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "product": ps[0].Name, "price": ps[0].Price, "cached_responses_removed": removed})
}

// info: lane, runtime, uptime, maintenance, flags and the proxy's request ids. Console, ops, doctor, route map
// and the livewire sibling list query it per lane (health stays at /__laneshift/health).
func (p *parity) info(w http.ResponseWriter, r *http.Request) {
	_, down, _ := p.h.Raw().Maint.Data(r.Context())
	flags := map[string]bool{}
	for _, n := range demoFlags {
		flags[n] = p.h.Ctx(r).Flag(n).On()
	}
	writeJSON(w, 200, map[string]any{"lane": "go", "ok": true, "runtime": runtime.Version(), "uptime_seconds": int(time.Since(started).Seconds()),
		"down": down, "flags": flags, "request_id": r.Header.Get("X-Laneshift-Request-Id"), "forwarded_for": r.Header.Get("X-Forwarded-For"), "path": r.URL.Path})
}

func (p *parity) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /lane/go/search", p.search)
	mux.HandleFunc("GET /search", p.search)
	mux.HandleFunc("GET /lane/go/api/v2/products", p.apiProducts)
	mux.HandleFunc("GET /api/v2/products", p.apiProducts)
	mux.HandleFunc("GET /lane/go/rcache/catalog", p.catalog)
	mux.HandleFunc("POST /lane/go/rcache/product", p.demoPost(p.updateProduct))
	mux.HandleFunc("GET /lane/go/info", p.info)
	mux.HandleFunc("GET /lane/go/flags", p.listFeatures)
	mux.HandleFunc("GET /lane/go/canary/state", p.canaryState)
	mux.HandleFunc("POST /lane/go/canary/{action}", p.demoPost(p.canaryAct))
}
