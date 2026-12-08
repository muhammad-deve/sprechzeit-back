package gemini

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

// A barge-in cancels the context while audio is still streaming. hedgeAfter
// returns at once, and the caller then closes the channel emit writes to, so
// emit must never be called after hedgeAfter has returned (this used to panic
// with "send on closed channel").
func TestHedgeNoEmitAfterReturn(t *testing.T) {
	c := &Client{}
	ctx, cancel := context.WithCancel(context.Background())
	var returned, late atomic.Bool
	stopped := make(chan struct{})
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	err := c.hedgeAfter(ctx, 0, func(ctx context.Context, emit func([]byte) bool) error {
		// Like an HTTP body read that does not notice the cancel right away.
		go func() {
			defer close(stopped)
			for i := 0; i < 50; i++ {
				emit([]byte{0, 0})
				time.Sleep(2 * time.Millisecond)
			}
		}()
		<-stopped
		return nil
	}, func([]byte) {
		if returned.Load() {
			late.Store(true)
		}
	})
	returned.Store(true)
	<-stopped
	if err == nil {
		t.Fatal("want the context error")
	}
	if late.Load() {
		t.Fatal("emit was called after hedgeAfter returned")
	}
}
