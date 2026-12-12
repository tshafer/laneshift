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
}

// Flag names a shared flag (cache entry laneshift:feature:<name>, §18).
//
//	if app.Flag("beta").OnFor(ctx, userID) { ... }
func (a *App) Flag(name string) FlagRef { return FlagRef{a, name} }

// On evaluates the flag for a guest in this lane.
//
// raw: features.Enabled(ctx, name, Who{Lane: lane})
func (f FlagRef) On(ctx context.Context) bool {
	return f.app.Features.Enabled(ctx, f.name, who(f.app.Lane, nil))
}

// OnFor evaluates the flag for a user (string, int, int64 or fmt.Stringer id). Errors read as off.
//
// raw: features.Enabled(ctx, name, Who{UserID: id, Lane: lane})
func (f FlagRef) OnFor(ctx context.Context, user any) bool {
	return f.app.Features.Enabled(ctx, f.name, who(f.app.Lane, user))
}

// Set writes the flag the way PHP's `laneshift:flags set` does.
func (f FlagRef) Set(ctx context.Context, fl laneshift.Flag) error {
	return f.app.Features.Set(ctx, f.name, fl)
}

// Delete removes the flag (it reads as off).
func (f FlagRef) Delete(ctx context.Context) error { return f.app.Features.Delete(ctx, f.name) }

// Require is middleware answering 404 unless the flag is on for the logged-in user.
//
// raw: features.Require(name, func(r) Who { ... })
func (f FlagRef) Require() Middleware {
	return f.app.Features.Require(f.name, func(r *http.Request) laneshift.Who {
		var id string
		if s := laneshift.FromContext(r.Context()); s != nil {
			id = s.UserID
		}
		return laneshift.Who{UserID: id, Lane: f.app.Lane}
	})
}
