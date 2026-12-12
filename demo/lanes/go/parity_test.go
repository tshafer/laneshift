package main

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestSearchShapeAndLikeEscape(t *testing.T) {
	r := testRenderer(t)
	for _, c := range []struct {
		q    string
		want int
	}{{"lamp", 1}, {"", 1}, {"nope", 0}, {"%25", 0}, {"a_p", 0}} {
		w := httptest.NewRecorder()
		r.app.search(w, httptest.NewRequest("GET", "/lane/go/search?q="+c.q, nil))
		var b struct {
			Lane  string           `json:"lane"`
			Count int              `json:"count"`
			Rows  []map[string]any `json:"results"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil || w.Code != 200 || b.Lane != "go" || b.Count != c.want || len(b.Rows) != c.want {
			t.Fatalf("q=%q: %d %s", c.q, w.Code, w.Body)
		}
	}
	w := httptest.NewRecorder()
	r.app.apiProducts(w, httptest.NewRequest("GET", "/api/v2/products?q=lamp", nil))
	var b map[string]any
	json.Unmarshal(w.Body.Bytes(), &b)
	if _, has := b["lane"]; has || b["count"] != float64(1) {
		t.Fatalf("shadow shape: %s", w.Body)
	}
}
