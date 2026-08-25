package intake_test

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/intake"
)

func TestConcurrentTrainsCannotOverdrawPretreatmentCapacity(t *testing.T) {
	pool, err := intake.NewCapacityPool(2000)
	if err != nil {
		t.Fatal(err)
	}
	const callers = 64
	ready := make(chan struct{})
	var accepted atomic.Int64
	var wait sync.WaitGroup
	wait.Add(callers)
	for index := 0; index < callers; index++ {
		go func(number int) {
			defer wait.Done()
			<-ready
			if _, reserveErr := pool.Reserve("train-"+string(rune('a'+number)), uuid.New(), 1400, time.Now()); reserveErr == nil {
				accepted.Add(1)
			}
		}(index)
	}
	close(ready)
	wait.Wait()
	if accepted.Load() != 1 {
		t.Fatalf("expected one accepted train, got %d", accepted.Load())
	}
	snapshot := pool.Snapshot()
	if snapshot.Committed > snapshot.Total || snapshot.Committed != 1400 {
		t.Fatalf("capacity was overdrawn: %+v", snapshot)
	}
}
