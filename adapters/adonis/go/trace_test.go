package adonis

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequest(t *testing.T) {
	trace := strings.Repeat("a", 32)
	for name, c := range map[string]struct{ id, parent, wantID, wantTrace string }{
		"adopted":    {"req-1", "00-" + trace + "-00f067aa0ba902b7-00", "req-1", trace},
		"minted":     {"", "", "", ""},
		"bad id":     {"a b", "ff-" + trace + "-00f067aa0ba902b7-01", "", ""},
		"zero trace": {"", "00-" + strings.Repeat("0", 32) + "-00f067aa0ba902b7-01", "", ""},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("X-Laneshift-Request-Id", c.id)
		r.Header.Set("Traceparent", c.parent)
		w := httptest.NewRecorder()
		Request(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(w, r)
		id, parts := w.Header().Get("X-Laneshift-Request-Id"), strings.Split(w.Header().Get("Traceparent"), "-")
		if c.wantID != "" && id != c.wantID || c.wantID == "" && len(id) != 36 {
			t.Errorf("%s: id %q", name, id)
		}
		if len(parts) != 4 || parts[2] == "00f067aa0ba902b7" || len(parts[2]) != 16 {
			t.Fatalf("%s: traceparent %v", name, parts)
		}
		if c.wantTrace != "" && (parts[1] != c.wantTrace || parts[3] != "00") || c.wantTrace == "" && parts[1] == trace {
			t.Errorf("%s: trace %v", name, parts)
		}
	}
}
