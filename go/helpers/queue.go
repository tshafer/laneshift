package helpers

import (
	"context"
	"fmt"
	"sync"
	"time"

	laneshift "github.com/dply-io/laneshift/go"
)

// Queue is Laravel's Queue facade for lane jobs: Push to dispatch, Handle/On to register a handler
// by name, Work to run them. Wire format and Redis keys are the raw laneshift.Queue's.
type Queue struct {
	raw *laneshift.Queue
	ctx context.Context
	reg *registry
}

type registry struct {
	mu  sync.RWMutex
	fns map[string]laneshift.HandlerFunc
}

func newQueue(raw *laneshift.Queue, ctx context.Context) *Queue {
	return &Queue{raw: raw, ctx: ctx, reg: &registry{fns: map[string]laneshift.HandlerFunc{}}}
}

// WithContext binds pushes (and Work) to ctx; the handler registry is shared.
func (q *Queue) WithContext(ctx context.Context) *Queue {
	return &Queue{raw: q.raw, ctx: ctx, reg: q.reg}
}

// Pending is a job being built: `dispatch(new J)->onQueue('q')->delay(5)`.
type Pending struct {
	q     *Queue
	queue string
	lane  string
	name  string
	data  any
	delay int
}

// Push starts dispatching a job for this lane onto queue; finish with Do.
//
//	id, err := app.Queue().Push("lanes", "send_receipt", order).Delay(5).Do()
//
// raw: queue.Push(ctx, queue, name, name, data, 5*time.Second)
func (q *Queue) Push(queue, name string, data any) Pending {
	return Pending{q: q, queue: queue, name: name, data: data}
}

// Delay postpones the job by n seconds.
func (p Pending) Delay(seconds int) Pending { p.delay = seconds; return p }

// To addresses the job to another lane ("rust", "go") instead of this one.
//
// raw: queue.PushTo(ctx, queue, lane, ...)
func (p Pending) To(lane string) Pending { p.lane = lane; return p }

// Do enqueues the job and returns its uuid.
func (p Pending) Do() (string, error) {
	d := time.Duration(p.delay) * time.Second
	if p.lane != "" {
		return p.q.raw.PushTo(p.q.ctx, p.queue, p.lane, p.name, p.name, p.data, d)
	}
	return p.q.raw.Push(p.q.ctx, p.queue, p.name, p.name, p.data, d)
}

// Handle registers fn for jobs whose handler name is name.
func (q *Queue) Handle(name string, fn laneshift.HandlerFunc) {
	q.reg.mu.Lock()
	q.reg.fns[name] = fn
	q.reg.mu.Unlock()
}

// On registers a typed handler: the job's data is decoded into T first.
//
//	helpers.On(app.Queue(), "send_receipt", func(ctx context.Context, o Order) error { ... })
//
// raw: queue.Work(ctx, queue, func(ctx, j) error { var o Order; j.Decode(&o); ... })
func On[T any](q *Queue, name string, fn func(ctx context.Context, data T) error) {
	q.Handle(name, func(ctx context.Context, j *laneshift.Job) error {
		var v T
		if err := j.Decode(&v); err != nil {
			return err
		}
		return fn(ctx, v)
	})
}

// Work consumes jobs addressed to this lane from queue until the app is closed (or the bound
// context ends), running the handler registered for each job. An unregistered handler fails the
// job (it lands in failed_jobs).
//
// raw: queue.Work(ctx, queue, yourSwitchOnJobHandler)
func (q *Queue) Work(queue string) error { return q.raw.Work(q.ctx, queue, q.dispatch) }

// WorkOnce runs at most one job (tests, cron-style workers).
func (q *Queue) WorkOnce(queue string) (bool, error) { return q.raw.WorkOnce(q.ctx, queue, q.dispatch) }

// Size is the number of waiting jobs.
func (q *Queue) Size(queue string) (int64, error) { return q.raw.Size(q.ctx, queue) }

func (q *Queue) dispatch(ctx context.Context, j *laneshift.Job) error {
	q.reg.mu.RLock()
	fn := q.reg.fns[j.Handler]
	q.reg.mu.RUnlock()
	if fn == nil {
		return fmt.Errorf("laneshift: no handler registered for job %q", j.Handler)
	}
	return fn(ctx, j)
}
