package helpers

import (
	"context"
	"net/http"

	laneshift "github.com/tshafer/laneshift/go"
)

// FlagRef is one shared feature flag: `flag('beta')`.
type FlagRef struct {
	app  *App
	name string
	ctx  context.Context
	user any // the subject On() evaluates for; nil = guest
}

// Flag names a shared flag (cache entry laneshift:feature:<name>, §18). On() evaluates it for a
// guest; Ctx.Flag evaluates for the logged-in user.
//
//	if app.Flag("beta").OnFor(userID) { ... }
func (a *App) Flag(name string) FlagRef { return FlagRef{app: a, name: name, ctx: a.ctx} }

// On evaluates the flag for the subject this ref was made for (a guest from app.Flag, the current
// user from ctx.Flag).
//
// raw: features.Enabled(ctx, name, Who{UserID: id, Lane: lane})
func (f FlagRef) On() bool { return f.OnFor(f.user) }

// OnFor evaluates the flag for a user (string, int, int64 or fmt.Stringer id). Errors read as off.
func (f FlagRef) OnFor(user any) bool {
	if s, ok := user.(string); ok && s == "" {
		user = nil
	}
	return f.app.raw.Features.Enabled(f.ctx, f.name, who(f.app.lane, user))
}

// Set writes the flag the way PHP's `laneshift:flags set` does.
func (f FlagRef) Set(fl laneshift.Flag) error { return f.app.raw.Features.Set(f.ctx, f.name, fl) }

// Delete removes the flag (it reads as off).
func (f FlagRef) Delete() error { return f.app.raw.Features.Delete(f.ctx, f.name) }

// Require is middleware answering 404 unless the flag is on for the logged-in user.
//
// raw: features.Require(name, func(r) Who { ... })
func (f FlagRef) Require() Middleware {
	return f.app.raw.Features.Require(f.name, func(r *http.Request) laneshift.Who {
		var id string
		if s := laneshift.FromContext(r.Context()); s != nil {
			id = s.UserID
		}
		return laneshift.Who{UserID: id, Lane: f.app.lane}
	})
}
