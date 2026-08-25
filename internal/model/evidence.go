package model

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

type EvidenceKind string

const (
	EvidencePretreatment EvidenceKind = "pretreatment"
	EvidenceQuality      EvidenceKind = "quality"
	EvidenceValve        EvidenceKind = "valve"
	EvidencePressure     EvidenceKind = "pressure"
	EvidenceFlush        EvidenceKind = "flush"
)

type Evidence struct {
	ID        uuid.UUID       `json:"id"`
	Kind      EvidenceKind    `json:"kind"`
	TrainID   string          `json:"train_id,omitempty"`
	CycleID   uuid.UUID       `json:"cycle_id,omitempty"`
	Revision  uint64          `json:"revision"`
	Value     float64         `json:"value"`
	Qualified bool            `json:"qualified"`
	Persisted bool            `json:"persisted"`
	Observed  time.Time       `json:"observed"`
	Fields    json.RawMessage `json:"fields,omitempty"`
}

func NewEvidence(kind EvidenceKind, trainID string, cycleID uuid.UUID, revision uint64, value float64, qualified bool, now time.Time) Evidence {
	return Evidence{
		ID:        uuid.New(),
		Kind:      kind,
		TrainID:   trainID,
		CycleID:   cycleID,
		Revision:  revision,
		Value:     value,
		Qualified: qualified,
		Observed:  now.UTC(),
	}
}

func (e Evidence) Validate() error {
	if e.ID == uuid.Nil {
		return errors.New("evidence id is required")
	}
	if e.Kind == "" {
		return errors.New("evidence kind is required")
	}
	if e.Observed.IsZero() {
		return errors.New("evidence observation time is required")
	}
	return nil
}

func (e Evidence) MarkPersisted() Evidence {
	e.Persisted = true
	return e
}

type DeviceCommand struct {
	ID            uuid.UUID `json:"id"`
	TrainID       string    `json:"train_id"`
	CycleID       uuid.UUID `json:"cycle_id"`
	DeviceID      string    `json:"device_id"`
	Step          string    `json:"step"`
	PressureEpoch uint64    `json:"pressure_epoch"`
	Accepted      bool      `json:"accepted"`
	Confirmed     bool      `json:"confirmed"`
	CreatedAt     time.Time `json:"created_at"`
	ConfirmedAt   time.Time `json:"confirmed_at,omitempty"`
}

func NewDeviceCommand(trainID string, cycleID uuid.UUID, deviceID, step string, epoch uint64, now time.Time) DeviceCommand {
	return DeviceCommand{
		ID:            uuid.New(),
		TrainID:       trainID,
		CycleID:       cycleID,
		DeviceID:      deviceID,
		Step:          step,
		PressureEpoch: epoch,
		CreatedAt:     now.UTC(),
	}
}

func (c DeviceCommand) Key() string {
	return c.TrainID + ":" + c.CycleID.String() + ":" + c.DeviceID + ":" + c.Step
}

func (c DeviceCommand) Accept() DeviceCommand {
	c.Accepted = true
	return c
}

func (c DeviceCommand) Confirm(now time.Time) DeviceCommand {
	c.Accepted = true
	c.Confirmed = true
	c.ConfirmedAt = now.UTC()
	return c
}
