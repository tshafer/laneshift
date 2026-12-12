package laneshift

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"reflect"
	"testing"
)

func phpResource(t *testing.T, cmd map[string]any) any {
	t.Helper()
	cmd["op"] = "resource"
	m := php3Raw(t, cmd)
	return m
}

func sameJSON(t *testing.T, name string, php any, goVal any) {
	t.Helper()
	var g any
	b, _ := marshalNoEscape(goVal)
	if err := json.Unmarshal(b, &g); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(php, g) {
		pb, _ := json.MarshalIndent(php, "", " ")
		gb, _ := json.MarshalIndent(g, "", " ")
		t.Errorf("%s differs\n--- php\n%s\n--- go\n%s", name, pb, gb)
	}
}

func items(from, to int) []map[string]any {
	var out []map[string]any
	for i := from; i <= to; i++ {
		out = append(out, map[string]any{"id": i, "name": fmt.Sprintf("item <%d> & co", i)})
	}
	return out
}

func TestPaginateAgainstLaravel(t *testing.T) {
	q := []Param{{"q", "a b&c"}, {"sort", "id"}}
	cases := []struct {
		name                       string
		total, perPage, page, rows int
		path                       string
		query                      []Param
	}{
		{"first", 23, 2, 1, 2, "http://x.test/api/items", nil},
		{"middle-query", 23, 2, 3, 2, "http://x.test/api/items", q},
		{"last-partial", 23, 5, 5, 3, "http://x.test/api/items/", nil},
		{"empty", 0, 15, 1, 0, "http://x.test/api/items", nil},
		{"single-page", 3, 15, 1, 3, "/items", nil},
		{"window-start", 400, 10, 3, 10, "http://x.test/p", nil},
		{"window-edge-7", 400, 10, 7, 10, "http://x.test/p", nil},
		{"window-edge-8", 400, 10, 8, 10, "http://x.test/p", nil},
		{"window-middle", 400, 10, 20, 10, "http://x.test/p", nil},
		{"window-near-end", 400, 10, 34, 10, "http://x.test/p", nil},
		{"window-end", 400, 10, 40, 10, "http://x.test/p", nil},
		{"small-13-pages", 130, 10, 6, 10, "http://x.test/p", nil},
		{"small-14-pages", 140, 10, 6, 10, "http://x.test/p", nil},
		{"path-with-query", 50, 10, 2, 10, "http://x.test/p?z=1", nil},
		{"query-has-page", 50, 10, 2, 10, "http://x.test/p", []Param{{"page", "9"}, {"a", "b"}}},
		{"page-beyond", 10, 10, 4, 0, "http://x.test/p", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows := items(1, c.rows)
			qm := map[string]string{}
			var qa []any
			for _, p := range c.query {
				qm[p.Key] = p.Value
				qa = append(qa, []string{p.Key, p.Value})
			}
			cmd := map[string]any{"kind": "length", "items": rows, "total": c.total, "per_page": c.perPage, "page": c.page, "path": c.path, "query_pairs": qa}
			want := phpResource(t, cmd)
			got := Paginate(rows, c.total, c.perPage, c.page, c.path, c.query)
			sameJSON(t, c.name, want, got)
		})
	}
}

func TestSimplePaginateAgainstLaravel(t *testing.T) {
	for _, c := range []struct {
		name          string
		rows, perPage int
		page          int
		q             []Param
	}{
		{"more", 3, 2, 2, nil}, {"last", 2, 2, 3, []Param{{"x", "y z"}}}, {"first-only", 1, 5, 1, nil}, {"empty", 0, 5, 1, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			rows := items(1, c.rows)
			var qa []any
			for _, p := range c.q {
				qa = append(qa, []string{p.Key, p.Value})
			}
			want := phpResource(t, map[string]any{"kind": "simple", "items": rows, "per_page": c.perPage, "page": c.page, "path": "http://x.test/api/items", "query_pairs": qa})
			sameJSON(t, c.name, want, SimplePaginate(rows, c.perPage, c.page, "http://x.test/api/items", c.q))
		})
	}
}

func TestCursorPaginateAgainstLaravel(t *testing.T) {
	enc := func(id int, next bool) string {
		return (&Cursor{Params: map[string]any{"id": id}, PointsToNext: next}).Encode()
	}
	for _, c := range []struct {
		name   string
		rows   int
		cursor string
	}{
		{"first-more", 3, ""}, {"first-last", 2, ""}, {"next-more", 3, enc(3, true)}, {"next-last", 1, enc(3, true)},
		{"prev-more", 3, enc(9, false)}, {"prev-first", 2, enc(9, false)}, {"empty", 0, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			rows := items(4, 3+c.rows)
			cmd := map[string]any{"kind": "cursor", "items": rows, "per_page": 2, "params": []string{"id"}, "path": "http://x.test/api/items", "query_pairs": []any{[]string{"q", "1"}}}
			var cur *Cursor
			if c.cursor != "" {
				cmd["cursor"] = c.cursor
				cur = DecodeCursor(c.cursor)
				if cur == nil {
					t.Fatal("decode")
				}
			}
			want := phpResource(t, cmd)
			sameJSON(t, c.name, want, CursorPaginate(rows, 2, "http://x.test/api/items", []Param{{"q", "1"}}, cur, []string{"id"}))
		})
	}
}

func TestCursorEncodingRoundTrips(t *testing.T) {
	c := &Cursor{Params: map[string]any{"created_at": "2024-05-01 10:00:00", "id": 7}, PointsToNext: true, keys: []string{"created_at", "id"}}
	enc := c.Encode()
	d := DecodeCursor(enc)
	if d == nil || !d.PointsToNext {
		t.Fatalf("decode %q", enc)
	}
	if v, _ := d.Parameter("created_at"); v != "2024-05-01 10:00:00" {
		t.Errorf("created_at %v", v)
	}
	if DecodeCursor("garbage!!") != nil || DecodeCursor("e30") != nil {
		t.Error("non-cursors must decode to nil")
	}
	// bytes equal to Laravel's encoder, including a multi-column cursor
	want := php3Raw(t, map[string]any{"op": "cursor_encode", "params": c.Params, "keys": c.keys, "next": true})
	if want.(map[string]any)["cursor"] != enc {
		t.Errorf("encode differs: php %v go %v", want, enc)
	}
}

func TestResourceWrap(t *testing.T) {
	want := phpResource(t, map[string]any{"kind": "plain", "items": items(1, 2)})
	sameJSON(t, "collection", want, ResourceCollection(items(1, 2)))
	b, _ := json.Marshal(ResourceCollection[int](nil))
	if string(b) != `{"data":[]}` {
		t.Errorf("nil collection: %s", b)
	}
	b, _ = json.Marshal(ResourceMake(map[string]int{"id": 1}))
	if string(b) != `{"data":{"id":1}}` {
		t.Errorf("make: %s", b)
	}
	rec := httptest.NewRecorder()
	WriteJSON(rec, 200, ResourceMake("a<b"))
	if rec.Body.String() != `{"data":"a<b"}` || rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("WriteJSON: %q", rec.Body.String())
	}
}

func TestQueryParams(t *testing.T) {
	got := QueryParams("q=a+b&page=3&z=%26&", "page")
	if !reflect.DeepEqual(got, []Param{{"q", "a b"}, {"z", "&"}}) {
		t.Errorf("%v", got)
	}
}
