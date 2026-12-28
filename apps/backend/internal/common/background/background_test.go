package background

import (
	"context"
	"sync/atomic"
	"testing"
)

func TestCloseWaitsForTasks(t *testing.T) {
	runner := NewRunner()
	var done atomic.Int32
	const count = 50
	for range count {
		runner.Submit(t.Context(), "count", func(context.Context) error {
			done.Add(1)
			return nil
		})
	}
	runner.Submit(t.Context(), "panic", func(context.Context) error { panic("test") })
	runner.Close(t.Context())
	if done.Load() != count {
		t.Errorf("%d tasks done, want %d", done.Load(), count)
	}
	runner.Submit(t.Context(), "late", func(context.Context) error { t.Error("ran after Close"); return nil })
}

func TestCloseCancelsSlowTasks(t *testing.T) {
	runner := NewRunner()
	started := make(chan struct{})
	runner.Submit(t.Context(), "slow", func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		return ctx.Err()
	})
	<-started
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	runner.Close(ctx) // Would hang for the whole task timeout without the cancellation.
}
