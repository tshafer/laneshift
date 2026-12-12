package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func testRenderer(t *testing.T) *renderer {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`CREATE TABLE users (id integer primary key, email text)`,
		`CREATE TABLE products (id integer primary key, name text, slug text, description text, price text, stock integer, featured integer, tags text, released_at datetime)`,
		`INSERT INTO products VALUES (1,'Brass <Lamp>','brass-lamp','A lamp','12.50',3,0,'["home","sale"]','2026-01-05 00:00:00')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	r, err := newRenderer(&app{db: db})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func get(t *testing.T, r *renderer, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	r.routes(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

func TestPagesRender(t *testing.T) {
	r := testRenderer(t)
	for path, want := range map[string]string{
		"/lane/go/shop":            `href="/lane/go/shop/brass-lamp"`,
		"/lane/go/shop?tag=home":   "Brass &lt;Lamp&gt;",
		"/lane/go/shop/brass-lamp": "released Jan 5, 2026",
		"/lane/go/cart":            `<a href="/lane/go/shop">Go shopping.</a>`,
	} {
		w := get(t, r, path)
		if w.Code != 200 || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%s: %d, missing %q\n%s", path, w.Code, want, w.Body)
		}
		if !strings.HasPrefix(w.Header().Get("Server-Timing"), "render;dur=") || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: headers %v", path, w.Header())
		}
	}
	if w := get(t, r, "/lane/go/shop?tag=nope"); strings.Contains(w.Body.String(), "brass-lamp") {
		t.Error("tag filter ignored")
	}
	if w := get(t, r, "/lane/go/shop/missing"); w.Code != 404 {
		t.Errorf("missing product: %d", w.Code)
	}
}
