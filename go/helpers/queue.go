package helpers

import (
	"context"
	"fmt"
	"sync"
	"time"

	laneshift "github.com/tshafer/laneshift/go"
)

// Queue is Laravel's Queue facade for lane jobs: Push to dispatch, On/Handle to register a handler
// by name, Work to run them. Wire format and Redis keys are the raw laneshift.Queue's.
type Queue struct {
	raw *laneshift.Queue
	mu  sync.RWMutex
	fns map[string]laneshift.HandlerFunc
}

func newQueue(raw *laneshift.Queue) *Queue {
	return &Queue{raw: raw, fns: map[string]laneshift.HandlerFunc{}}
}

// Raw is the raw queue.
func (q *Queue) Raw() *laneshift.Queue { return q.raw }

// Push dispatches a job for this lane onto queue (Job::dispatch()->onQueue(queue)). The optional
// delay is in seconds (->delay(60)). It returns the job uuid.
//
// raw: queue.Push(ctx, queue, handler, handler, data, time.Duration(delay)*time.Second)
func (q *Queue) Push(ctx context.Context, queue, handler string, data any, delay ...int) (string, error) {
	return q.raw.Push(ctx, queue, handler, handler, data, delayOf(delay))
}

// PushTo dispatches a job addressed to another lane ("rust", "go").
//
// raw: queue.PushTo(ctx, queue, lane, handler, handler, data, delay)
func (q *Queue) PushTo(ctx context.Context, queue, lane, handler string, data any, delay ...int) (string, error) {
	return q.raw.PushTo(ctx, queue, lane, handler, handler, data, delayOf(delay))
}

func delayOf(d []int) time.Duration {
	if len(d) == 0 {
		return 0
	}
	return secs(d[0])
}

// Handle registers fn for jobs whose handler name is name.
func (q *Queue) Handle(name string, fn laneshift.HandlerFunc) {
	q.mu.Lock()
	q.fns[name] = fn
	q.mu.Unlock()
}

// On registers a typed handler: the job's data is decoded into T first.
//
//	helpers.On(app.Queue, "send_receipt", func(ctx context.Context, o Order) error { ... })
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

// Work consumes jobs addressed to this lane from queue until ctx ends, running the handler
// registered for each job. An unregistered handler fails the job (it lands in failed_jobs).
//
// raw: queue.Work(ctx, queue, yourSwitchOnJobHandler)
func (q *Queue) Work(ctx context.Context, queue string) error {
	return q.raw.Work(ctx, queue, q.dispatch)
}

// WorkOnce runs at most one job (useful in tests and cron-style workers).
func (q *Queue) WorkOnce(ctx context.Context, queue string) (bool, error) {
	return q.raw.WorkOnce(ctx, queue, q.dispatch)
}

// Size is the number of waiting jobs.
func (q *Queue) Size(ctx context.Context, queue string) (int64, error) { return q.raw.Size(ctx, queue) }

func (q *Queue) dispatch(ctx context.Context, j *laneshift.Job) error {
	q.mu.RLock()
	fn := q.fns[j.Handler]
	q.mu.RUnlock()
	if fn == nil {
		return fmt.Errorf("laneshift: no handler registered for job %q", j.Handler)
	}
	return fn(ctx, j)
}
