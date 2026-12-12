package helpers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	laneshift "github.com/tshafer/laneshift/go"
	"github.com/tshafer/laneshift/go/helpers"
)

// Each benchmark pair runs the same work through the raw API and through the helper. The helper
// numbers include everything the helper adds (seconds->Duration, the generic decode, the Ctx).
//
//	go test ./helpers -run xxx -bench . -benchmem -count 5

func BenchmarkCacheGet(b *testing.B) {
	flush(b)
	app := boot(b, nil)
	raw := app.Raw().Cache
	app.Cache().Put("bench:s", "hello world", 600)
	app.Cache().Put("bench:n", 12345, 600)
	app.Cache().Put("bench:u", user{7, "Ann", []string{"a", "b"}}, 600)

	b.Run("string/raw", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			v, ok, err := raw.Get(bg, "bench:s")
			if s, _ := v.(string); !ok || err != nil || s == "" {
				b.Fatal()
			}
		}
	})
	b.Run("string/helper", func(b *testing.B) {
		c := app.Cache()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			s, ok, err := helpers.Get[string](c, "bench:s")
			if !ok || err != nil || s == "" {
				b.Fatal()
			}
		}
	})
	b.Run("int/raw", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			v, ok, err := raw.Get(bg, "bench:n")
			if n, _ := v.(int64); !ok || err != nil || n == 0 {
				b.Fatal()
			}
		}
	})
	b.Run("int/helper", func(b *testing.B) {
		c := app.Cache()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			n, ok, err := helpers.Get[int](c, "bench:n")
			if !ok || err != nil || n == 0 {
				b.Fatal()
			}
		}
	})
	b.Run("struct/raw", func(b *testing.B) { // what you write by hand for a JSON-in-cache struct
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			v, ok, err := raw.Get(bg, "bench:u")
			s, _ := v.(string)
			var u user
			if !ok || err != nil || jsonUnmarshal(s, &u) != nil {
				b.Fatal()
			}
		}
	})
	b.Run("struct/helper", func(b *testing.B) {
		c := app.Cache()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			u, ok, err := helpers.Get[user](c, "bench:u")
			if !ok || err != nil || u.ID == 0 {
				b.Fatal()
			}
		}
	})
}

func BenchmarkCachePut(b *testing.B) {
	flush(b)
	app := boot(b, nil)
	raw := app.Raw().Cache
	b.Run("raw", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if raw.Put(bg, "bench:put", "hello world", 60*time.Second) != nil {
				b.Fatal()
			}
		}
	})
	b.Run("helper", func(b *testing.B) {
		c := app.Cache()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if c.Put("bench:put", "hello world", 60) != nil {
				b.Fatal()
			}
		}
	})
}

func BenchmarkLock(b *testing.B) {
	flush(b)
	app := boot(b, nil)
	raw := app.Raw().Cache
	b.Run("raw", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			ok, err := raw.WithLock(bg, "bench:lock", 10*time.Second, func() error { return nil })
			if !ok || err != nil {
				b.Fatal()
			}
		}
	})
	b.Run("helper", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, ok, err := helpers.LockGet(app, "bench:lock", 10, func() (struct{}, error) { return struct{}{}, nil })
			if !ok || err != nil {
				b.Fatal()
			}
		}
	})
}

func BenchmarkSessionLoad(b *testing.B) {
	flush(b)
	app := boot(b, nil, helpers.WithMaintenanceExcept("/*"))
	out := php(b, map[string]any{"op": "make_session", "driver": "redis", "cookie": cookie, "token": csrfToken, "user_id": 42, "serialization": "php"})
	req := func() *http.Request {
		r := httptest.NewRequest("GET", "/me", nil)
		r.AddCookie(&http.Cookie{Name: cookie, Value: out["cookie"].(string)})
		return r
	}
	sm := app.Raw().Sessions

	// Load from the cookie: decrypt + Redis GET + PHP unserialize.
	b.Run("load/raw", func(b *testing.B) {
		r := req()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			s, err := sm.Load(r)
			if err != nil || s.UserID != "42" {
				b.Fatal(err)
			}
		}
	})
	b.Run("load/helper", func(b *testing.B) { // app.Ctx(r) without middleware loads lazily
		r := req()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			id, ok := app.Ctx(r).UserID()
			if !ok || id != 42 {
				b.Fatal()
			}
		}
	})

	// A whole request through the stack: raw chain vs app.Web().
	rawH := app.Raw().Tracing.Middleware(app.Raw().Maint.Middleware(sm.Middleware(sm.CSRFMiddleware(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if s := laneshift.FromContext(r.Context()); s == nil || s.UserID != "42" {
				panic("no session")
			}
		})))))
	webH := app.Web()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id, ok := app.Ctx(r).UserID(); !ok || id != 42 {
			panic("no session")
		}
	}))
	b.Run("stack/raw", func(b *testing.B) { benchHandler(b, rawH, req()) })
	b.Run("stack/helper", func(b *testing.B) { benchHandler(b, webH, req()) })
}

func benchHandler(b *testing.B, h http.Handler, r *http.Request) {
	w := &nullWriter{h: http.Header{}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.ServeHTTP(w, r)
	}
}

type nullWriter struct{ h http.Header }

func (w *nullWriter) Header() http.Header         { return w.h }
func (w *nullWriter) Write(p []byte) (int, error) { return len(p), nil }
func (w *nullWriter) WriteHeader(int)             {}

func BenchmarkThrottle(b *testing.B) {
	flush(b)
	app := boot(b, nil)
	ok := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	rawH := app.Raw().Limiter.Throttle("api", func(r *http.Request) []laneshift.Limit {
		return []laneshift.Limit{laneshift.PerMinute(1 << 40).By(laneshift.ClientIP(r))}
	})(ok)
	helperH := app.Throttle("api", 1<<40)(ok)
	r := httptest.NewRequest("GET", "/", nil)
	b.Run("raw", func(b *testing.B) { benchHandler(b, rawH, r) })
	b.Run("helper", func(b *testing.B) { benchHandler(b, helperH, r) })
}

func BenchmarkQueuePush(b *testing.B) {
	flush(b)
	app := boot(b, nil)
	raw := app.Raw().Queue
	data := receipt{9, "a@b.c"}
	b.Run("raw", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := raw.Push(bg, "lanes", "send_receipt", "send_receipt", data, 0); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("helper", func(b *testing.B) {
		q := app.Queue()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if _, err := q.Push("lanes", "send_receipt", data).Do(); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkFlag(b *testing.B) {
	flush(b)
	app := boot(b, nil)
	app.Flag("bench").Set(laneshift.Flag{Enabled: true, Percentage: 50})
	feats := app.Raw().Features
	b.Run("raw", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			feats.Enabled(bg, "bench", laneshift.Who{UserID: "123", Lane: "go"})
		}
	})
	b.Run("helper", func(b *testing.B) {
		f := app.Flag("bench")
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			f.OnFor("123")
		}
	})
}
