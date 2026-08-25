package pump_test

import (
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-118/internal/energy"
	"github.com/wyw14/cry-118/internal/journal"
	"github.com/wyw14/cry-118/internal/pump"
)

type pairHook struct {
	mu    sync.Mutex
	count int
	open  chan struct{}
}

func newPairHook() *pairHook {
	return &pairHook{open: make(chan struct{})}
}

func (h *pairHook) Reach(string) {
	h.mu.Lock()
	h.count++
	if h.count == 2 {
		close(h.open)
	}
	h.mu.Unlock()
	<-h.open
}

func TestEnergyFeedbackDoesNotDeadlockPumpControl(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	pumpStates, err := pump.NewStateStore([]string{"hp-train-2"}, now)
	if err != nil {
		t.Fatal(err)
	}
	energyStates, err := energy.NewStateStore([]string{"px-train-2"}, now)
	if err != nil {
		t.Fatal(err)
	}
	controller := pump.NewController(pumpStates, clock)
	listener := energy.NewListener(energyStates, controller, clock)
	energyController := energy.NewController(energyStates, journal.NewCommandLedger(nil, clock), clock)
	if _, err := energyController.Assign("px-train-2", "train-2", 3); err != nil {
		t.Fatal(err)
	}
	controller.BindEnergy(listener)
	if _, err := controller.Start("hp-train-2", "train-2", 60, 3); err != nil {
		t.Fatal(err)
	}
	hook := newPairHook()
	controller.BindCoordinationHook(hook)
	listener.BindCoordinationHook(hook)
	done := make(chan error, 2)
	go func() {
		_, startErr := controller.Start("hp-train-2", "train-2", 62, 3)
		done <- startErr
	}()
	go func() {
		_, feedbackErr := listener.Apply(energy.Feedback{DeviceID: "px-train-2", TrainID: "train-2", Efficiency: 0.25, Epoch: 3, ObservedAt: now})
		done <- feedbackErr
	}()
	deadline := time.After(500 * time.Millisecond)
	for completed := 0; completed < 2; completed++ {
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-deadline:
			t.Fatal("pump control and energy feedback deadlocked")
		}
	}
}
