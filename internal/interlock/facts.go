package interlock

import (
	"sort"
	"time"

	"github.com/wyw14/cry-118/internal/brine"
	"github.com/wyw14/cry-118/internal/energy"
	"github.com/wyw14/cry-118/internal/intake"
	"github.com/wyw14/cry-118/internal/membrane"
	"github.com/wyw14/cry-118/internal/product"
	"github.com/wyw14/cry-118/internal/pump"
)

type Facts struct {
	TrainID     string                  `json:"train_id"`
	Membrane    membrane.State          `json:"membrane"`
	Pump        pump.State              `json:"pump"`
	Energy      energy.State            `json:"energy"`
	Brine       brine.State             `json:"brine"`
	Product     product.ValveState      `json:"product"`
	Intake      intake.CapacitySnapshot `json:"intake"`
	Isolations  []string                `json:"isolations"`
	CollectedAt time.Time               `json:"collected_at"`
}

type FactSource struct {
	Membranes *membrane.Registry
	Pumps     *pump.StateStore
	Energy    *energy.StateStore
	Brine     *brine.Store
	Product   *product.ValveController
	Intake    *intake.Service
	Isolation *membrane.IsolationStore
	clock     func() time.Time
}

func NewFactSource(membranes *membrane.Registry, pumps *pump.StateStore, energyStore *energy.StateStore, brineStore *brine.Store, productValves *product.ValveController, intakeService *intake.Service, isolations *membrane.IsolationStore, clock func() time.Time) *FactSource {
	if clock == nil {
		clock = time.Now
	}
	return &FactSource{Membranes: membranes, Pumps: pumps, Energy: energyStore, Brine: brineStore, Product: productValves, Intake: intakeService, Isolation: isolations, clock: clock}
}

func (s *FactSource) Collect(trainID, pumpID, energyID string) Facts {
	membraneState, _ := s.Membranes.State(trainID)
	pumpState, _ := s.Pumps.Get(pumpID)
	energyState, _ := s.Energy.Get(energyID)
	brineState, _ := s.Brine.Get(trainID)
	productState, _ := s.Product.State(trainID)
	isolations := s.Isolation.Active(trainID)
	labels := make([]string, 0, len(isolations))
	for _, isolation := range isolations {
		labels = append(labels, isolation.Owner+":"+isolation.Reason)
	}
	sort.Strings(labels)
	return Facts{
		TrainID:     trainID,
		Membrane:    membraneState,
		Pump:        pumpState,
		Energy:      energyState,
		Brine:       brineState,
		Product:     productState,
		Intake:      s.Intake.Snapshot(),
		Isolations:  labels,
		CollectedAt: s.clock().UTC(),
	}
}
