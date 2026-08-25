package energy

import (
	"errors"
	"sort"
	"sync"
	"time"
)

type State struct {
	DeviceID   string    `json:"device_id"`
	TrainID    string    `json:"train_id"`
	Efficiency float64   `json:"efficiency"`
	BypassOpen bool      `json:"bypass_open"`
	Active     bool      `json:"active"`
	Epoch      uint64    `json:"epoch"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type StateStore struct {
	mu     sync.RWMutex
	states map[string]State
}

func NewStateStore(deviceIDs []string, now time.Time) (*StateStore, error) {
	if len(deviceIDs) == 0 {
		return nil, errors.New("at least one energy recovery device is required")
	}
	store := &StateStore{states: map[string]State{}}
	for _, id := range deviceIDs {
		if id == "" {
			return nil, errors.New("energy recovery device id is required")
		}
		store.states[id] = State{DeviceID: id, Efficiency: 1, UpdatedAt: now.UTC()}
	}
	return store, nil
}

func (s *StateStore) Get(deviceID string) (State, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.states[deviceID]
	return state, ok
}

func (s *StateStore) Put(state State) error {
	if state.DeviceID == "" || state.Efficiency < 0 || state.Efficiency > 1 {
		return errors.New("invalid energy recovery state")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	existing, ok := s.states[state.DeviceID]
	if !ok {
		return errors.New("energy recovery device not found")
	}
	if state.Epoch < existing.Epoch {
		return errors.New("energy recovery epoch is stale")
	}
	s.states[state.DeviceID] = state
	return nil
}

func (s *StateStore) ForTrain(trainID string) (State, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, state := range s.states {
		if state.TrainID == trainID {
			return state, true
		}
	}
	return State{}, false
}

func (s *StateStore) States() []State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	states := make([]State, 0, len(s.states))
	for _, state := range s.states {
		states = append(states, state)
	}
	sort.Slice(states, func(i, j int) bool { return states[i].DeviceID < states[j].DeviceID })
	return states
}
