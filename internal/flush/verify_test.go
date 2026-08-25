package flush_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/flush"
	"github.com/wyw14/cry-118/internal/quality"
)

func TestFlushCompletionWaitsForRinseQualityProof(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	cycleID := uuid.New()
	proofID := uuid.New()
	registry := quality.NewRinseRegistry()
	window := quality.WindowProof{ID: proofID, TrainID: "train-1", Metric: "rinse_conductivity", Revision: 4, Average: 42, Spread: 0.4, Qualified: true, Persisted: false, ObservedAt: now}
	rinse := quality.RinseProof{TrainID: "train-1", CycleID: cycleID, VolumeLiters: 1200, ValveSequence: 9, Quality: window}
	if err := registry.Put(rinse); err != nil {
		t.Fatal(err)
	}
	barrier, err := flush.NewCompletionBarrier(registry, 1000, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := barrier.Complete("train-1", cycleID, true, 9); err == nil {
		t.Fatal("flush completed before the stable rinse proof was persisted")
	}
	rinse.Quality.Persisted = true
	if err := registry.Put(rinse); err != nil {
		t.Fatal(err)
	}
	evidence, err := barrier.Complete("train-1", cycleID, true, 9)
	if err != nil {
		t.Fatalf("persisted current rinse proof should complete flush: %v", err)
	}
	if evidence.Rinse.Quality.ID != proofID || !evidence.Rinse.Quality.Persisted {
		t.Fatalf("completion recorded the wrong quality proof: %+v", evidence)
	}
}
