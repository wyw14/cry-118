package system

import (
	"time"

	"github.com/wyw14/cry-118/internal/brine"
	"github.com/wyw14/cry-118/internal/energy"
	"github.com/wyw14/cry-118/internal/interlock"
	"github.com/wyw14/cry-118/internal/membrane"
	"github.com/wyw14/cry-118/internal/model"
	"github.com/wyw14/cry-118/internal/pretreat"
	"github.com/wyw14/cry-118/internal/product"
	"github.com/wyw14/cry-118/internal/pump"
)

type JournalPartition struct {
	Name   string `json:"name"`
	Cursor uint64 `json:"cursor"`
}

type SoakRuntime struct {
	State     model.SoakState `json:"state"`
	Remaining time.Duration   `json:"remaining"`
}

type RuntimeState struct {
	CollectedAt   time.Time              `json:"collected_at"`
	Phases        []model.TrainPhase     `json:"phases"`
	Filters       []pretreat.FilterState `json:"filters"`
	Proofs        []pretreat.Proof       `json:"pretreatment_proofs"`
	Membranes     []membrane.State       `json:"membranes"`
	Pumps         []pump.State           `json:"pumps"`
	Energy        []energy.State         `json:"energy"`
	Brine         []brine.State          `json:"brine"`
	ProductValves []product.ValveState   `json:"product_valves"`
	Permits       []product.Permit       `json:"permits"`
	Interlocks    []interlock.Decision   `json:"interlocks"`
	Soaks         []SoakRuntime          `json:"soaks"`
	Partitions    []JournalPartition     `json:"journal_partitions"`
}

func (a *Application) RuntimeState() (RuntimeState, error) {
	partitions, err := a.Journal.Partitions()
	if err != nil {
		return RuntimeState{}, err
	}
	journalPartitions := make([]JournalPartition, 0, len(partitions))
	for _, partition := range partitions {
		journalPartitions = append(journalPartitions, JournalPartition{Name: partition, Cursor: a.Journal.Cursor(partition)})
	}
	soaks := make([]SoakRuntime, 0, len(a.Config.TrainIDs))
	for _, trainID := range a.Config.TrainIDs {
		if state, ok := a.Soaks.State(trainID); ok {
			soaks = append(soaks, SoakRuntime{State: state, Remaining: a.Soaks.Remaining(trainID)})
		}
	}
	return RuntimeState{
		CollectedAt:   a.clock().UTC(),
		Phases:        model.AllPhases(),
		Filters:       a.Pretreatment.States(),
		Proofs:        a.Pretreatment.Proofs(),
		Membranes:     a.Membranes.States(),
		Pumps:         a.PumpRecovery.States(),
		Energy:        a.Energy.States(),
		Brine:         a.Brine.States(),
		ProductValves: a.Product.States(),
		Permits:       a.Permits.All(),
		Interlocks:    a.Interlocks.Decisions(),
		Soaks:         soaks,
		Partitions:    journalPartitions,
	}, nil
}

func (a *Application) ProductPermit(trainID string) (product.Permit, bool) {
	return a.Permits.Current(trainID)
}

func (a *Application) TrainIsolated(trainID string) bool {
	return a.Isolations.Isolated(trainID)
}
