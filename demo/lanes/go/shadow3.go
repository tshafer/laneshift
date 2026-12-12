package main

import (
	"net/http"
	"strings"
)

// shadowRoutes: /api/v3/products, the Go twin of Rust's /api/v2/products. The route map marks /api/v3/* shadow:true,
// so the proxy answers with this handler and silently replays the request to PHP and diffs the two bodies.
// Same body as PHP's LaneController::apiProducts: {count, data[]} with no "lane" key, so the diff is about data only.
func (r *round3a) shadowRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v3/products", r.apiProductsShadowed)
}

func (r *round3a) apiProductsShadowed(w http.ResponseWriter, req *http.Request) {
	term := req.URL.Query().Get("q")
	like := "%" + strings.NewReplacer(`%`, `\%`, `_`, `\_`).Replace(term) + "%"
	rows, err := r.apiRows(req, `WHERE name LIKE ? ESCAPE '\' OR description LIKE ? ESCAPE '\' ORDER BY name LIMIT ?`, like, like, 10)
	if err != nil {
		reply(w, 500, map[string]any{"error": err.Error()})
		return
	}
	reply(w, 200, map[string]any{"count": len(rows), "data": rows})
}
