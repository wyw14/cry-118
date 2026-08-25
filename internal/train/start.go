package train

import (
	"errors"
	"time"

	"github.com/wyw14/cry-118/internal/intake"
	"github.com/wyw14/cry-118/internal/model"
	"github.com/wyw14/cry-118/internal/product"
	"github.com/wyw14/cry-118/internal/pump"
)

type StartRequest struct {
	TrainID     string  `json:"train_id"`
	FilterID    string  `json:"filter_id"`
	PumpID      string  `json:"pump_id"`
	Flow        float64 `json:"flow"`
	PressureBar float64 `json:"pressure_bar"`
}

type StartResult struct {
	Train       model.Train        `json:"train"`
	Intake      intake.Reservation `json:"intake"`
	ProductSlot product.Slot       `json:"product_slot"`
	Pump        pump.State         `json:"pump"`
}

type Starter struct {
	readiness *Readiness
	admission *Admission
	manifold  *product.Manifold
	pumps     *pump.Controller
	clock     func() time.Time
}

func NewStarter(readiness *Readiness, admission *Admission, manifold *product.Manifold, pumps *pump.Controller, clock func() time.Time) *Starter {
	if clock == nil {
		clock = time.Now
	}
	return &Starter{readiness: readiness, admission: admission, manifold: manifold, pumps: pumps, clock: clock}
}

func (s *Starter) Start(current model.Train, request StartRequest) (StartResult, error) {
	if request.TrainID != current.ID || request.PumpID == "" {
		return StartResult{}, errors.New("start request does not match train")
	}
	if _, err := s.readiness.Require(request.TrainID, request.FilterID); err != nil {
		return StartResult{}, err
	}
	started, err := current.BeginCycle(request.Flow, s.clock())
	if err != nil {
		return StartResult{}, err
	}
	reservation, err := s.admission.Reserve(started.ID, started.CycleID, request.Flow)
	if err != nil {
		return StartResult{}, err
	}
	slot, err := s.manifold.Reserve(started.ID, started.CycleID)
	if err != nil {
		s.admission.Release(started.CycleID)
		return StartResult{}, err
	}
	pressurizing, err := started.Transition(model.PhasePressurizing, s.clock())
	if err != nil {
		s.manifold.Release(slot.ID, started.CycleID)
		s.admission.Release(started.CycleID)
		return StartResult{}, err
	}
	pumpState, err := s.pumps.Start(request.PumpID, started.ID, request.PressureBar, started.PressureEpoch)
	if err != nil {
		s.manifold.Release(slot.ID, started.CycleID)
		s.admission.Release(started.CycleID)
		failed, transitionErr := pressurizing.Transition(model.PhaseFailed, s.clock())
		return StartResult{Train: failed, ProductSlot: slot}, errors.Join(err, transitionErr)
	}
	return StartResult{Train: pressurizing, Intake: reservation, ProductSlot: slot, Pump: pumpState}, nil
}
