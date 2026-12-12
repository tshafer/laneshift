package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFillBladeEscapes(t *testing.T) {
	got := fill(`<meta content="__LS_CSRF__"><b>__LS_EMAIL__</b> __LS_UID__ <i class="badge __LS_LANE__">__LS_LANE__</i>`, "go", "tok", "7", `a'b"<c>&`)
	want := `<meta content="tok"><b>a&#039;b&quot;&lt;c&gt;&amp;</b> 7 <i class="badge go">go</i>`
	if got != want {
		t.Fatalf("got %s", got)
	}
}

func TestPagesStaticPassThroughAndBoot(t *testing.T) {
	d := t.TempDir()
	docs := filepath.Join(d, "docs")
	os.MkdirAll(filepath.Join(docs, "guide"), 0o755)
	os.WriteFile(filepath.Join(docs, "index.html"), []byte("docs home"), 0o644)
	os.WriteFile(filepath.Join(docs, "guide", "x.html"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(d, "secret.txt"), []byte("no"), 0o644)
	os.WriteFile(filepath.Join(d, "p.guest.html"), []byte("page"), 0o644)
	os.WriteFile(filepath.Join(d, "manifest.json"), []byte(`{"pages":{"/demo/home":{"guest":"p.guest.html","user":"p.user.html"}},
	  "static":[{"prefix":"/docs/","dir":"`+docs+`","docs":true}]}`), 0o644)
	p := &pages{dir: d, lane: "go"}
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		p.serve(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	for path, want := range map[string]int{"/docs/": 200, "/docs/guide/x": 200, "/docs/../secret.txt": 404, "/docs/..%2fsecret.txt": 404, "/nope": 404} {
		if w := get(path); w.Code != want {
			t.Errorf("%s = %d, want %d", path, w.Code, want)
		}
	}
	w := get("/demo/home?a=1")
	if w.Code != http.StatusFound || !strings.Contains(w.Header().Get("Location"), "/lane/boot?next=%2Fdemo%2Fhome%3Fa%3D1") {
		t.Errorf("no session: %d %s", w.Code, w.Header().Get("Location"))
	}
	if w = get("/demo/home?booted=1"); w.Code != 200 || w.Body.String() != "page" || w.Header().Get("X-Served-By") != "go" {
		t.Errorf("booted guest: %d %q", w.Code, w.Body.String())
	}
}
