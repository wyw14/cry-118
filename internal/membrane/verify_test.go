package membrane_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-118/internal/membrane"
	"github.com/wyw14/cry-118/internal/model"
)

func TestMaintenanceReleaseKeepsFoulingIsolation(t *testing.T) {
	store := membrane.NewIsolationStore()
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	maintenance := model.Isolation{TrainID: "train-4", Owner: "maintenance.session-18", Reason: "inspection", Since: now}
	fouling := model.Isolation{TrainID: "train-4", Owner: "membrane.fouling", Reason: "sustained differential pressure", Since: now.Add(time.Second)}
	if _, err := store.Add(maintenance); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Add(fouling); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Release("train-4", maintenance.Owner, maintenance.Reason); err != nil {
		t.Fatal(err)
	}
	active := store.Active("train-4")
	if !store.Isolated("train-4") || len(active) != 1 {
		t.Fatalf("maintenance release cleared another isolation owner: %+v", active)
	}
	if active[0].Owner != fouling.Owner || active[0].Reason != fouling.Reason {
		t.Fatalf("wrong isolation survived maintenance release: %+v", active[0])
	}
}
