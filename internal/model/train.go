package model

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Train struct {
	ID              string     `json:"id"`
	CycleID         uuid.UUID  `json:"cycle_id"`
	Phase           TrainPhase `json:"phase"`
	PressureEpoch   uint64     `json:"pressure_epoch"`
	RequestedFlow   float64    `json:"requested_flow"`
	PressureBar     float64    `json:"pressure_bar"`
	Conductivity    float64    `json:"conductivity"`
	QualityRevision uint64     `json:"quality_revision"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func NewTrain(id string, now time.Time) (Train, error) {
	if id == "" {
		return Train{}, errors.New("train id is required")
	}
	return Train{
		ID:        id,
		CycleID:   uuid.Nil,
		Phase:     PhaseIdle,
		UpdatedAt: now.UTC(),
	}, nil
}

func (t Train) Validate() error {
	if t.ID == "" {
		return errors.New("train id is required")
	}
	if !t.Phase.Valid() {
		return fmt.Errorf("train %s has invalid phase %q", t.ID, t.Phase)
	}
	if t.RequestedFlow < 0 || t.PressureBar < 0 || t.Conductivity < 0 {
		return fmt.Errorf("train %s has a negative process value", t.ID)
	}
	if t.Phase != PhaseIdle && t.CycleID == uuid.Nil {
		return fmt.Errorf("train %s has active phase without cycle", t.ID)
	}
	return nil
}

func (t Train) BeginCycle(flow float64, now time.Time) (Train, error) {
	if t.Phase != PhaseIdle && t.Phase != PhaseFailed {
		return Train{}, fmt.Errorf("train %s cannot begin from %s", t.ID, t.Phase)
	}
	if flow <= 0 {
		return Train{}, errors.New("requested flow must be positive")
	}
	t.CycleID = uuid.New()
	t.Phase = PhasePriming
	t.RequestedFlow = flow
	t.PressureEpoch++
	t.UpdatedAt = now.UTC()
	return t, t.Validate()
}

func (t Train) Transition(next TrainPhase, now time.Time) (Train, error) {
	if err := t.Phase.RequireTransition(next); err != nil {
		return Train{}, err
	}
	t.Phase = next
	t.UpdatedAt = now.UTC()
	if next == PhaseIdle {
		t.CycleID = uuid.Nil
		t.RequestedFlow = 0
		t.PressureBar = 0
	}
	return t, t.Validate()
}

func (t Train) WithQuality(value float64, revision uint64, now time.Time) Train {
	t.Conductivity = value
	t.QualityRevision = revision
	t.UpdatedAt = now.UTC()
	return t
}

func (t Train) WithPressure(value float64, epoch uint64, now time.Time) Train {
	if epoch >= t.PressureEpoch {
		t.PressureBar = value
		t.PressureEpoch = epoch
		t.UpdatedAt = now.UTC()
	}
	return t
}
