package flush_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/flush"
	"github.com/wyw14/cry-118/internal/journal"
	"github.com/wyw14/cry-118/internal/model"
)

func TestSoakRecoveryPreservesOriginalDeadline(t *testing.T) {
	started := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	manager := flush.NewSoakManager(func() time.Time { return started })
	state, err := manager.Start("train-1", uuid.New(), 30*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	snapshot := model.NewSystemSnapshot(started.Add(25 * time.Minute))
	snapshot.Soaks[state.TrainID] = state
	store, err := journal.NewSnapshotStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(snapshot); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	restart := started.Add(25 * time.Minute)
	recovered := flush.NewSoakManager(func() time.Time { return restart })
	if err := recovered.Restore(loaded.Soaks["train-1"]); err != nil {
		t.Fatal(err)
	}
	remaining := recovered.Remaining("train-1")
	if remaining != 5*time.Minute {
		t.Fatalf("restart reset soak duration, remaining=%s want=5m", remaining)
	}
}
