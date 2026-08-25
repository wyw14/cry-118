package pretreat

import (
	"errors"
	"sync"
	"time"
)

type FilterState struct {
	ID          string    `json:"id"`
	Revision    uint64    `json:"revision"`
	Backwashing bool      `json:"backwashing"`
	Available   bool      `json:"available"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type FilterBank struct {
	mu      sync.RWMutex
	filters map[string]FilterState
	clock   func() time.Time
}

func NewFilterBank(ids []string, clock func() time.Time) (*FilterBank, error) {
	if len(ids) == 0 {
		return nil, errors.New("at least one pretreatment filter is required")
	}
	if clock == nil {
		clock = time.Now
	}
	bank := &FilterBank{filters: map[string]FilterState{}, clock: clock}
	for _, id := range ids {
		if id == "" {
			return nil, errors.New("filter id is required")
		}
		bank.filters[id] = FilterState{ID: id, Revision: 1, Available: true, UpdatedAt: clock().UTC()}
	}
	return bank, nil
}

func (b *FilterBank) State(id string) (FilterState, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	state, ok := b.filters[id]
	return state, ok
}

func (b *FilterBank) BeginBackwash(id string) (FilterState, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	state, ok := b.filters[id]
	if !ok {
		return FilterState{}, errors.New("filter not found")
	}
	if state.Backwashing {
		return FilterState{}, errors.New("filter backwash already active")
	}
	state.Backwashing = true
	state.Available = false
	state.Revision++
	state.UpdatedAt = b.clock().UTC()
	b.filters[id] = state
	return state, nil
}

func (b *FilterBank) CompleteBackwash(id string) (FilterState, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	state, ok := b.filters[id]
	if !ok {
		return FilterState{}, errors.New("filter not found")
	}
	if !state.Backwashing {
		return FilterState{}, errors.New("filter backwash is not active")
	}
	state.Backwashing = false
	state.Available = true
	state.UpdatedAt = b.clock().UTC()
	b.filters[id] = state
	return state, nil
}

func (b *FilterBank) States() []FilterState {
	b.mu.RLock()
	defer b.mu.RUnlock()
	states := make([]FilterState, 0, len(b.filters))
	for _, state := range b.filters {
		states = append(states, state)
	}
	return states
}
