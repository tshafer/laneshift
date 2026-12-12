package helpers

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	laneshift "github.com/tshafer/laneshift/go"
)

// Ctx is everything a handler wants to know about the current request, in one value: the logged-in
// user, CSRF, the Sanctum token, the request id and a logger. It is also a context.Context, so
// it can be passed to anything that wants one, and c.Cache() / c.Queue() are the app's cache and
// queue bound to the request's lifetime:
//
//	c := app.Ctx(r)
//	if !c.Check() { ... }
//	c.Cache().Put("last_seen:"+c.UserIDStr(), time.Now().Unix(), 3600)
//
// Behind Web() the Ctx is built once per request and app.Ctx(r) is a context lookup. Without
// Web() it is built on demand and loads the session lazily. A Ctx belongs to one request and is not
// safe for concurrent use by several goroutines.
type Ctx struct {
	context.Context
	App *App
	R   *http.Request

	sess       *laneshift.Session
	sessLoaded bool
	tok        *laneshift.AccessToken
	tokLoaded  bool
	cache      *Cache
	queue      *Queue
}

// Cache is app.Cache() bound to this request's context.
func (c *Ctx) Cache() *Cache {
	if c.cache == nil {
		c.cache = c.App.cache.WithContext(c.Context)
	}
	return c.cache
}

// Queue is app.Queue() bound to this request's context.
func (c *Ctx) Queue() *Queue {
	if c.queue == nil {
		c.queue = c.App.queue.WithContext(c.Context)
	}
	return c.queue
}

func (c *Ctx) lockEnv() (*laneshift.Cache, context.Context) { return c.App.raw.Cache, c.Context }

type ctxKey struct{}

// Ctx returns the request's Ctx.
//
// raw: laneshift.FromContext(r.Context()) for the session, TraceFromContext, LoggerFromContext, ...
func (a *App) Ctx(r *http.Request) *Ctx {
	if c, ok := r.Context().Value(ctxKey{}).(*Ctx); ok {
		return c
	}
	return &Ctx{Context: r.Context(), App: a, R: r}
}

// Session is the decoded Laravel session, nil for a guest.
//
// raw: sessions.Load(r) / laneshift.FromContext(ctx)
func (c *Ctx) Session() *laneshift.Session {
	if !c.sessLoaded {
		c.sessLoaded = true
		if s := laneshift.FromContext(c.Context); s != nil {
			c.sess = s
		} else if s, err := c.App.raw.Sessions.Load(c.R); err == nil {
			c.sess = s
		}
	}
	return c.sess
}

// Check reports whether a user is logged in (Auth::check()).
func (c *Ctx) Check() bool { s := c.Session(); return s != nil && s.Authenticated() }

// Guest is !Check() (Auth::guest()).
func (c *Ctx) Guest() bool { return !c.Check() }

// UserID is the numeric id of the logged-in user (Auth::id()); ok is false for guests and for
// non-numeric ids (use UserIDStr then).
func (c *Ctx) UserID() (int64, bool) {
	if s := c.Session(); s != nil {
		return s.UserIDInt()
	}
	return 0, false
}

// UserIDStr is the user id as a string, "" for guests (works for uuid/ulid keys too).
func (c *Ctx) UserIDStr() string {
	if s := c.Session(); s != nil {
		return s.UserID
	}
	return ""
}

// CSRFToken is the session's CSRF token ("" for guests); render it with csrf_token() semantics.
func (c *Ctx) CSRFToken() string {
	if s := c.Session(); s != nil {
		return s.CSRFToken
	}
	return ""
}

// CSRFOK checks X-CSRF-TOKEN / X-XSRF-TOKEN / _token against the session.
//
// raw: sessions.VerifyCSRF(r, session)
func (c *Ctx) CSRFOK() bool { return c.App.raw.Sessions.VerifyCSRF(c.R, c.Session()) }

// Token is the Sanctum token for this request (nil when unauthenticated or no database).
//
// raw: sanctum.Authenticate(r) / laneshift.TokenFromContext(ctx)
func (c *Ctx) Token() *laneshift.AccessToken {
	if !c.tokLoaded {
		c.tokLoaded = true
		if t := laneshift.TokenFromContext(c.Context); t != nil {
			c.tok = t
		} else if c.App.raw.Sanctum != nil {
			if t, err := c.App.raw.Sanctum.Authenticate(c.R); err == nil {
				c.tok = t
			}
		}
	}
	return c.tok
}

// Can reports whether the Sanctum token carries ability (`$request->user()->tokenCan('x')`).
func (c *Ctx) Can(ability string) bool { t := c.Token(); return t != nil && t.Can(ability) }

// RequestID is the proxy's X-Laneshift-Request-Id (or the one this lane minted).
//
// raw: laneshift.RequestIDFromContext(ctx)
func (c *Ctx) RequestID() string { return laneshift.RequestIDFromContext(c.Context) }

// TraceID is the W3C trace id of this request.
func (c *Ctx) TraceID() string { return laneshift.TraceFromContext(c.Context).TraceID }

// Log is the request logger: every line carries request_id, trace_id and span_id.
//
//	c.Log().Info("order placed", "order", 7)
//
// raw: laneshift.LoggerFromContext(ctx).InfoContext(ctx, msg, args...)
func (c *Ctx) Log() Log { return Log{c.Context} }

// Log writes JSON log lines for one request.
type Log struct{ ctx context.Context }

func (l Log) Debug(msg string, args ...any) {
	laneshift.LoggerFromContext(l.ctx).DebugContext(l.ctx, msg, args...)
}
func (l Log) Info(msg string, args ...any) {
	laneshift.LoggerFromContext(l.ctx).InfoContext(l.ctx, msg, args...)
}
func (l Log) Warn(msg string, args ...any) {
	laneshift.LoggerFromContext(l.ctx).WarnContext(l.ctx, msg, args...)
}
func (l Log) Error(msg string, args ...any) {
	laneshift.LoggerFromContext(l.ctx).ErrorContext(l.ctx, msg, args...)
}

// Logger is the underlying *slog.Logger for code that wants slog directly.
func (l Log) Logger() *slog.Logger { return laneshift.LoggerFromContext(l.ctx) }

// Flag is a shared feature flag for the current user and lane: `c.Flag("beta").On()`.
func (c *Ctx) Flag(name string) FlagRef {
	return FlagRef{app: c.App, name: name, ctx: c.Context, user: c.UserIDStr()}
}

// who builds the evaluation subject for a user id of any common type.
func who(lane string, user any) laneshift.Who {
	w := laneshift.Who{Lane: lane}
	switch u := user.(type) {
	case nil:
	case string:
		w.UserID = u
	case int64:
		w.UserID = fmt.Sprint(u)
	case int:
		w.UserID = fmt.Sprint(u)
	case fmt.Stringer:
		w.UserID = u.String()
	default:
		w.UserID = fmt.Sprint(u)
	}
	return w
}
