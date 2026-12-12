package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	laneshift "github.com/dply-io/laneshift/go"
)

// round3a serves the demos of features 24-27: signed URLs, Crypt + Hash, validation, resources and
// pagination. Every reply carries X-Served-By: go and `"lane":"go"`. PHP has matching
// endpoints under /demo/r3/... (Round3GoController), so the pages can cross-check both ways.
type round3a struct {
	*app
	signed *laneshift.Signed
	crypt  *laneshift.Crypt
	hash   *laneshift.Hash
}

func newRound3a(a *app, cfg *laneshift.Config) (*round3a, error) {
	s, err := laneshift.NewSignedFromConfig(cfg)
	if err != nil {
		return nil, err
	}
	// The public demo endpoints never touch APP_KEY itself: an encrypt/decrypt endpoint keyed with it
	// would let anyone forge or read Laravel's encrypted cookies and sessions. PHP derives the same key.
	c, err := laneshift.NewCrypt(demoCryptKey(cfg.App.Key))
	if err != nil {
		return nil, err
	}
	h := laneshift.NewHash()
	if h.Cost > 12 {
		h.Cost = 12
	}
	return &round3a{app: a, signed: s, crypt: c, hash: h}, nil
}

// demoCryptKey is HMAC-SHA256(APP_KEY, "laneshift-demo-crypt"), in APP_KEY's base64: form.
func demoCryptKey(appKey string) string {
	raw := strings.TrimPrefix(appKey, "base64:")
	if b, err := base64.StdEncoding.DecodeString(raw); err == nil && strings.HasPrefix(appKey, "base64:") {
		raw = string(b)
	}
	m := hmac.New(sha256.New, []byte(raw))
	m.Write([]byte("laneshift-demo-crypt"))
	return "base64:" + base64.StdEncoding.EncodeToString(m.Sum(nil))
}

func (r *round3a) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /lane/go/signed/make", r.signedMake)
	mux.Handle("GET /lane/go/signed/dl/{id}", r.signed.Middleware()(http.HandlerFunc(r.signedDownload)))
	mux.HandleFunc("POST /lane/go/crypt", r.cryptEncrypt)
	mux.HandleFunc("POST /lane/go/crypt/decrypt", r.cryptDecrypt)
	mux.HandleFunc("POST /lane/go/hash", r.hashMake)
	mux.HandleFunc("POST /lane/go/hash/check", r.hashCheck)
	mux.HandleFunc("POST /lane/go/validate", r.validate)
	mux.HandleFunc("GET /lane/go/resources", r.resources)
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("X-Served-By", "go")
	laneshift.WriteJSON(w, status, v)
}

func readJSON(r *http.Request, v any) bool {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v) == nil
}

// signedMake signs a link to the download route of `target` (php or go) for id, optionally
// expiring after ttl seconds. Go can sign for PHP and PHP for Go: same key, same algorithm.
func (r *round3a) signedMake(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()
	target := q.Get("target")
	if target != "php" && target != "go" {
		target = "go"
	}
	id := q.Get("id")
	if id == "" {
		id = "7"
	}
	base := RequestBase(req)
	raw := base + "/lane/go/signed/dl/" + url.PathEscape(id)
	if target == "php" {
		raw = base + "/demo/r3/signed/dl/" + url.PathEscape(id)
	}
	var expires time.Time
	if ttl, _ := strconv.Atoi(q.Get("ttl")); ttl != 0 {
		expires = time.Now().Add(time.Duration(ttl) * time.Second)
	}
	out := map[string]any{"lane": "go", "target": target, "url": r.signed.Make(raw, expires), "temporary": !expires.IsZero()}
	if !expires.IsZero() {
		out["expires"] = expires.Unix()
	}
	reply(w, 200, out)
}

func (r *round3a) signedDownload(w http.ResponseWriter, req *http.Request) {
	reply(w, 200, map[string]any{"lane": "go", "ok": true, "id": req.PathValue("id"), "message": "signature valid"})
}

// RequestBase is scheme://host of the request as the browser sent it (proxy headers honoured).
func RequestBase(r *http.Request) string {
	u := laneshift.RequestURL(r)
	if i := strings.Index(u, "://"); i >= 0 {
		if j := strings.IndexByte(u[i+3:], '/'); j >= 0 {
			return u[:i+3+j]
		}
	}
	return u
}

func (r *round3a) cryptEncrypt(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Value string `json:"value"`
	}
	if !readJSON(req, &in) {
		reply(w, 400, map[string]any{"lane": "go", "error": "bad json"})
		return
	}
	p, err := r.crypt.EncryptString(in.Value)
	if err != nil {
		reply(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	reply(w, 200, map[string]any{"lane": "go", "cipher": r.crypt.Cipher, "payload": p})
}

func (r *round3a) cryptDecrypt(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Payload string `json:"payload"`
	}
	if !readJSON(req, &in) {
		reply(w, 400, map[string]any{"lane": "go", "error": "bad json"})
		return
	}
	v, err := r.crypt.DecryptString(in.Payload)
	if err != nil {
		reply(w, 422, map[string]any{"lane": "go", "error": "The payload is invalid."})
		return
	}
	reply(w, 200, map[string]any{"lane": "go", "value": v})
}

func (r *round3a) hashMake(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Plain string `json:"plain"`
	}
	if !readJSON(req, &in) {
		reply(w, 400, map[string]any{"lane": "go", "error": "bad json"})
		return
	}
	h, err := r.hash.Make(in.Plain)
	if err != nil {
		reply(w, 500, map[string]any{"lane": "go", "error": err.Error()})
		return
	}
	reply(w, 200, map[string]any{"lane": "go", "hash": h, "needs_rehash": r.hash.NeedsRehash(h)})
}

var demoBcrypt = regexp.MustCompile(`^\$2[aby]\$\d{2}\$[./A-Za-z0-9]{53}$`)

func bcryptCost(h string) int { n, _ := strconv.Atoi(h[4:6]); return n }

func (r *round3a) hashCheck(w http.ResponseWriter, req *http.Request) {
	var in struct {
		Plain string `json:"plain"`
		Hash  string `json:"hash"`
	}
	if !readJSON(req, &in) {
		reply(w, 400, map[string]any{"lane": "go", "error": "bad json"})
		return
	}
	if !demoBcrypt.MatchString(in.Hash) || bcryptCost(in.Hash) > 12 {
		// Hash.Check would burn 2^cost rounds for whatever cost the caller wrote into the hash.
		reply(w, 422, map[string]any{"lane": "go", "error": "Only bcrypt hashes up to cost 12 are accepted by the demo."})
		return
	}
	reply(w, 200, map[string]any{"lane": "go", "match": r.hash.Check(in.Plain, in.Hash), "needs_rehash": r.hash.NeedsRehash(in.Hash)})
}

// demoRules are the rules the validation page posts against, identical in PHP and Go.
var demoRules = []laneshift.FieldRule{
	{Field: "name", Rules: "required|string|min:2|max:40"},
	{Field: "email", Rules: "required|email"},
	{Field: "slug", Rules: "required|alpha_dash|max:40|unique:products,slug"},
	{Field: "age", Rules: "required|integer|between:18,120"},
	{Field: "website", Rules: "nullable|url"},
	{Field: "password", Rules: "required|string|min:8|confirmed"},
	{Field: "tags.*", Rules: "string|alpha_dash|max:12"},
}

func (r *round3a) validate(w http.ResponseWriter, req *http.Request) {
	var in any
	dec := json.NewDecoder(http.MaxBytesReader(w, req.Body, 1<<20))
	dec.UseNumber()
	if err := dec.Decode(&in); err != nil {
		in = map[string]any{}
	}
	v := laneshift.ValidatorMakeOrdered(in, demoRules)
	v.DB = &laneshift.SQLPresence{DB: r.db}
	out, errs := v.Validate()
	if errs != nil {
		w.Header().Set("X-Served-By", "go")
		errs.Write(w)
		return
	}
	delete(out, "password")
	reply(w, 200, map[string]any{"lane": "go", "validated": out})
}

func (r *round3a) countProducts(ctx context.Context) (int, error) {
	var n int
	return n, r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM products`).Scan(&n)
}

type productRow struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Price string `json:"price"`
	Stock int64  `json:"stock"`
}

func (r *round3a) rows(ctx context.Context, where string, args ...any) ([]productRow, error) {
	ps, err := r.app.products(ctx, where, args...)
	if err != nil {
		return nil, err
	}
	out := make([]productRow, len(ps))
	for i, p := range ps {
		out[i] = productRow{p.ID, p.Name, p.Slug, p.Price, p.Stock}
	}
	return out, nil
}

// resources paginates the product table three ways (kind=length|simple|cursor) the way
// Resource::collection(Product::paginate()) / simplePaginate / cursorPaginate answer in Laravel.
func (r *round3a) resources(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	if perPage < 1 || perPage > 50 {
		perPage = 5
	}
	page, _ := strconv.Atoi(q.Get("page"))
	path := RequestBase(req) + "/lane/go/resources"
	ctx := req.Context()
	fail := func(err error) { reply(w, 500, map[string]any{"lane": "go", "error": err.Error()}) }
	kind := q.Get("kind")
	extra := laneshift.QueryParams(req.URL.RawQuery, "page", "cursor")
	switch kind {
	case "simple":
		page = max(page, 1)
		rows, err := r.rows(ctx, `ORDER BY id LIMIT ? OFFSET ?`, perPage+1, (page-1)*perPage)
		if err != nil {
			fail(err)
			return
		}
		reply(w, 200, withLane(laneshift.SimplePaginate(rows, perPage, page, path, extra)))
	case "cursor":
		cur := laneshift.DecodeCursor(q.Get("cursor"))
		where, args := `ORDER BY id LIMIT ?`, []any{perPage + 1}
		if cur != nil {
			id, _ := cur.Parameter("id")
			if cur.PointsToNext {
				where, args = `WHERE id > ? ORDER BY id LIMIT ?`, []any{fmt.Sprint(id), perPage + 1}
			} else {
				where, args = `WHERE id < ? ORDER BY id DESC LIMIT ?`, []any{fmt.Sprint(id), perPage + 1}
			}
		}
		rs, err := r.rows(ctx, where, args...)
		if err != nil {
			fail(err)
			return
		}
		maps := make([]map[string]any, len(rs))
		for i, p := range rs {
			maps[i] = map[string]any{"id": p.ID, "name": p.Name, "slug": p.Slug, "price": p.Price, "stock": p.Stock}
		}
		reply(w, 200, withLane(laneshift.CursorPaginate(maps, perPage, path, extra, cur, []string{"id"})))
	default:
		page = max(page, 1)
		total, err := r.countProducts(ctx)
		if err != nil {
			fail(err)
			return
		}
		rows, err := r.rows(ctx, `ORDER BY id LIMIT ? OFFSET ?`, perPage, (page-1)*perPage)
		if err != nil {
			fail(err)
			return
		}
		reply(w, 200, withLane(laneshift.Paginate(rows, total, perPage, page, path, extra)))
	}
}

// withLane adds "lane":"go" after the Laravel-shaped keys (it sorts last, so the standard keys keep their order).
func withLane(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return append(b[:len(b)-1], []byte(`,"lane":"go"}`)...)
}
