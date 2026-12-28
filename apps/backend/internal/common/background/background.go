// Package background runs work that must not delay the answer to a request, such as sending email.
package background

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

const (
	workerCount   = 8
	queueCapacity = 1000
	taskTimeout   = 30 * time.Second
)

type task struct {
	ctx  context.Context
	name string
	run  func(ctx context.Context) error
}

// Runner owns its goroutines: Close waits for them.
type Runner struct {
	queue    chan task
	workers  sync.WaitGroup
	stop     context.CancelFunc
	stopped  context.Context
	mu       sync.RWMutex
	isClosed bool
}

func NewRunner() *Runner {
	stopped, stop := context.WithCancel(context.Background())
	runner := &Runner{queue: make(chan task, queueCapacity), stop: stop, stopped: stopped}
	for range workerCount {
		runner.workers.Go(runner.work)
	}
	return runner
}

// Submit never blocks. The task keeps the values of ctx (the request id) but not its cancellation.
func (r *Runner) Submit(ctx context.Context, name string, run func(ctx context.Context) error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.isClosed {
		slog.ErrorContext(ctx, "background task refused: shutting down", "task", name)
		return
	}
	select {
	case r.queue <- task{context.WithoutCancel(ctx), name, run}:
	default:
		slog.ErrorContext(ctx, "background task refused: queue is full", "task", name)
	}
}

// Close takes no new tasks and waits for the accepted ones; when ctx ends they are cancelled.
func (r *Runner) Close(ctx context.Context) {
	r.mu.Lock()
	r.isClosed = true
	close(r.queue)
	r.mu.Unlock()

	unregister := context.AfterFunc(ctx, r.stop)
	defer unregister()
	r.workers.Wait()
	r.stop()
}

func (r *Runner) work() {
	for next := range r.queue {
		r.runTask(next)
	}
}

func (r *Runner) runTask(next task) {
	ctx, cancel := context.WithTimeout(next.ctx, taskTimeout)
	defer cancel()
	defer context.AfterFunc(r.stopped, cancel)()
	defer func() {
		if reason := recover(); reason != nil {
			slog.ErrorContext(ctx, "background task panicked", "task", next.name, "panic", reason)
		}
	}()
	if err := next.run(ctx); err != nil {
		slog.ErrorContext(ctx, "background task failed", "task", next.name, "error", err)
	}
}
