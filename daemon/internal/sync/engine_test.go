package sync

import (
	"context"
	"testing"
	"time"
)

func TestWorkerExitsOnCanceledContext(t *testing.T) {
	engine := &Engine{queue: make(chan workItem, 1)}
	engine.queue <- workItem{}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		engine.worker(ctx)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not exit after context cancellation")
	}
}
