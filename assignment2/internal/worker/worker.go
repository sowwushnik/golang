package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/sowwushnik/assignment2/internal/store"
)

func Start(ctx context.Context, s *store.Store[string, string], countFn func() int64, interval time.Duration) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)
		t := time.NewTicker(interval)
		defer t.Stop()

		for {
			select {
			case <-t.C:
				fmt.Printf("[worker] requests=%d keys=%d\n", countFn(), len(s.Snapshot()))
			case <-ctx.Done():
				fmt.Println("[worker] stopped")
				return
			}
		}
	}()

	return done
}
