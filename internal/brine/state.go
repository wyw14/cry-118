package brine

import (
	"errors"
	"sort"
	"sync"
	"time"
)

type State struct {
	TrainID     string    `json:"train_id"`
	ValveID     string    `json:"valve_id"`
	Open        bool      `json:"open"`
	PressureBar float64   `json:"pressure_bar"`
	Fault       string    `json:"fault,omitempty"`
	Sequence    uint64    `json:"sequence"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Store struct {
	mu     sync.RWMutex
	states map[string]State
}

func NewStore(trainIDs []string, now time.Time) (*Store, error) {
	if len(trainIDs) == 0 {
		return nil, errors.New("at least one brine path is required")
	}
	store := &Store{states: map[string]State{}}
	for _, trainID := range trainIDs {
		if trainID == "" {
			return nil, errors.New("brine train id is required")
		}
		store.states[trainID] = State{TrainID: trainID, ValveID: "brine-" + trainID, Open: true, UpdatedAt: now.UTC()}
	}
	return store, nil
}

func (s *Store) Get(trainID string) (State, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.states[trainID]
	return state, ok
}

func (s *Store) Put(state State) error {
	if state.TrainID == "" || state.ValveID == "" || state.PressureBar < 0 {
		return errors.New("invalid brine state")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.states[state.TrainID]; !ok {
		return errors.New("brine train not found")
	}
	s.states[state.TrainID] = state
	return nil
}

func (s *Store) States() []State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	states := make([]State, 0, len(s.states))
	for _, state := range s.states {
		states = append(states, state)
	}
	sort.Slice(states, func(i, j int) bool { return states[i].TrainID < states[j].TrainID })
	return states
}
