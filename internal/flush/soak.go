package flush

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/model"
)

type SoakManager struct {
	mu     sync.RWMutex
	states map[string]model.SoakState
	clock  func() time.Time
}

func NewSoakManager(clock func() time.Time) *SoakManager {
	if clock == nil {
		clock = time.Now
	}
	return &SoakManager{states: map[string]model.SoakState{}, clock: clock}
}

func (m *SoakManager) Start(trainID string, cycleID uuid.UUID, duration time.Duration) (model.SoakState, error) {
	if trainID == "" || cycleID == uuid.Nil || duration <= 0 {
		return model.SoakState{}, errors.New("train, cycle and positive soak duration are required")
	}
	now := m.clock().UTC()
	state := model.SoakState{TrainID: trainID, CycleID: cycleID.String(), Active: true, Started: now, Deadline: now.Add(duration), Duration: duration}
	m.mu.Lock()
	m.states[trainID] = state
	m.mu.Unlock()
	return state, nil
}

func (m *SoakManager) Restore(state model.SoakState) error {
	if state.TrainID == "" || state.CycleID == "" || state.Started.IsZero() || state.Deadline.IsZero() || state.Duration <= 0 {
		return errors.New("complete soak snapshot is required")
	}
	if state.Deadline.Before(state.Started) {
		return errors.New("soak deadline precedes start")
	}
	if !m.clock().Before(state.Deadline) {
		state.Active = false
	}
	m.mu.Lock()
	m.states[state.TrainID] = state
	m.mu.Unlock()
	return nil
}

func (m *SoakManager) State(trainID string) (model.SoakState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	state, ok := m.states[trainID]
	return state, ok
}

func (m *SoakManager) Complete(trainID string) (model.SoakState, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	state, ok := m.states[trainID]
	if !ok {
		return model.SoakState{}, errors.New("soak state not found")
	}
	if m.clock().Before(state.Deadline) {
		return model.SoakState{}, errors.New("soak deadline has not elapsed")
	}
	state.Active = false
	m.states[trainID] = state
	return state, nil
}

func (m *SoakManager) Remaining(trainID string) time.Duration {
	state, ok := m.State(trainID)
	if !ok {
		return 0
	}
	return state.Remaining(m.clock())
}
