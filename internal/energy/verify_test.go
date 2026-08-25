package energy_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/energy"
	"github.com/wyw14/cry-118/internal/journal"
)

func TestHandoverRetryDoesNotRepeatBypassSwitch(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	states, err := energy.NewStateStore([]string{"px-3", "px-backup"}, now)
	if err != nil {
		t.Fatal(err)
	}
	ledger := journal.NewCommandLedger(nil, clock)
	controller := energy.NewController(states, ledger, clock)
	if _, err := controller.Assign("px-3", "train-3", 7); err != nil {
		t.Fatal(err)
	}
	coordinator := energy.NewHandoverCoordinator(controller, clock)
	handover, err := coordinator.Begin("train-3", uuid.New(), "px-3", "px-backup", 7)
	if err != nil {
		t.Fatal(err)
	}
	first, waiting, err := coordinator.Execute(handover)
	if err != nil {
		t.Fatal(err)
	}
	retry, waiting, err := coordinator.Retry(waiting)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != retry.ID {
		t.Fatalf("retry created a second device action: first=%s retry=%s", first.ID, retry.ID)
	}
	if commands := ledger.Commands(); len(commands) != 1 {
		t.Fatalf("expected one accepted handover step, got %d", len(commands))
	}
	if waiting.Step != "await-bypass-confirmation" {
		t.Fatalf("retry did not return to confirmation wait: %+v", waiting)
	}
}
