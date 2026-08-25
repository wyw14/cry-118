package model

import (
	"errors"
	"sort"
	"time"
)

type Isolation struct {
	TrainID  string    `json:"train_id"`
	Owner    string    `json:"owner"`
	Reason   string    `json:"reason"`
	Since    time.Time `json:"since"`
	Revision uint64    `json:"revision"`
}

func (i Isolation) Key() string {
	return i.Owner + ":" + i.Reason
}

func (i Isolation) Validate() error {
	if i.TrainID == "" || i.Owner == "" || i.Reason == "" {
		return errors.New("isolation train, owner and reason are required")
	}
	if i.Since.IsZero() {
		return errors.New("isolation time is required")
	}
	return nil
}

type SoakState struct {
	TrainID  string        `json:"train_id"`
	CycleID  string        `json:"cycle_id"`
	Active   bool          `json:"active"`
	Started  time.Time     `json:"started"`
	Deadline time.Time     `json:"deadline"`
	Duration time.Duration `json:"duration"`
}

func (s SoakState) Remaining(now time.Time) time.Duration {
	if !s.Active || s.Deadline.IsZero() || !now.Before(s.Deadline) {
		return 0
	}
	return s.Deadline.Sub(now)
}

type SystemSnapshot struct {
	Version    uint64                   `json:"version"`
	CreatedAt  time.Time                `json:"created_at"`
	Trains     map[string]Train         `json:"trains"`
	Isolations map[string][]Isolation   `json:"isolations"`
	Soaks      map[string]SoakState     `json:"soaks"`
	Commands   map[string]DeviceCommand `json:"commands"`
	Cursors    map[string]uint64        `json:"cursors"`
}

func NewSystemSnapshot(now time.Time) SystemSnapshot {
	return SystemSnapshot{
		Version:    1,
		CreatedAt:  now.UTC(),
		Trains:     map[string]Train{},
		Isolations: map[string][]Isolation{},
		Soaks:      map[string]SoakState{},
		Commands:   map[string]DeviceCommand{},
		Cursors:    map[string]uint64{},
	}
}

func (s SystemSnapshot) TrainIDs() []string {
	ids := make([]string, 0, len(s.Trains))
	for id := range s.Trains {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (s SystemSnapshot) Clone() SystemSnapshot {
	copyValue := NewSystemSnapshot(s.CreatedAt)
	copyValue.Version = s.Version
	for key, value := range s.Trains {
		copyValue.Trains[key] = value
	}
	for key, values := range s.Isolations {
		copyValue.Isolations[key] = append([]Isolation(nil), values...)
	}
	for key, value := range s.Soaks {
		copyValue.Soaks[key] = value
	}
	for key, value := range s.Commands {
		copyValue.Commands[key] = value
	}
	for key, value := range s.Cursors {
		copyValue.Cursors[key] = value
	}
	return copyValue
}
