package train_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/intake"
	"github.com/wyw14/cry-118/internal/membrane"
	"github.com/wyw14/cry-118/internal/model"
	"github.com/wyw14/cry-118/internal/pretreat"
	"github.com/wyw14/cry-118/internal/product"
	"github.com/wyw14/cry-118/internal/pump"
	"github.com/wyw14/cry-118/internal/train"
)

type unavailableEnergy struct{}

func (unavailableEnergy) SnapshotForPump(string) pump.EnergySnapshot {
	return pump.EnergySnapshot{Efficiency: 0.1, BypassOpen: true}
}

func TestFailedTrainStartReleasesProductSlot(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	bank, err := pretreat.NewFilterBank([]string{"filter-2"}, clock)
	if err != nil {
		t.Fatal(err)
	}
	pretreatment := pretreat.NewBackwashService(bank, pretreat.NewProofStore(clock))
	if _, err := pretreatment.Submit("filter-2", 1, 0.2, 0.5, true); err != nil {
		t.Fatal(err)
	}
	pool, err := intake.NewCapacityPool(3000)
	if err != nil {
		t.Fatal(err)
	}
	admission := train.NewAdmission(intake.NewService(pool, clock))
	manifold, err := product.NewManifold(1, clock)
	if err != nil {
		t.Fatal(err)
	}
	pumpStates, err := pump.NewStateStore([]string{"hp-train-4"}, now)
	if err != nil {
		t.Fatal(err)
	}
	pumps := pump.NewController(pumpStates, clock)
	pumps.BindEnergy(unavailableEnergy{})
	starter := train.NewStarter(train.NewReadiness(pretreatment, membrane.NewIsolationStore()), admission, manifold, pumps, clock)
	current, err := model.NewTrain("train-4", now)
	if err != nil {
		t.Fatal(err)
	}
	result, err := starter.Start(current, train.StartRequest{TrainID: "train-4", FilterID: "filter-2", PumpID: "hp-train-4", Flow: 1200, PressureBar: 60})
	if err == nil || result.Train.Phase != model.PhaseFailed {
		t.Fatalf("pump rejection should fail the cycle, result=%+v err=%v", result, err)
	}
	if snapshot := manifold.Snapshot(); snapshot.Used != 0 {
		t.Fatalf("failed cycle retained %d manifold slots: %+v", snapshot.Used, snapshot.Slots)
	}
	if _, err := manifold.Reserve("train-1", uuid.New()); err != nil {
		t.Fatalf("healthy train could not reserve released slot: %v", err)
	}
}
