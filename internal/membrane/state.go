package membrane

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-118/internal/model"
)

type State struct {
	TrainID         string           `json:"train_id"`
	Phase           model.TrainPhase `json:"phase"`
	DifferentialBar float64          `json:"differential_bar"`
	Conductivity    float64          `json:"conductivity"`
	QualityRevision uint64           `json:"quality_revision"`
	FoulingIndex    float64          `json:"fouling_index"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

type Registry struct {
	mu     sync.RWMutex
	states map[string]State
}

func NewRegistry(trainIDs []string, now time.Time) (*Registry, error) {
	if len(trainIDs) == 0 {
		return nil, errors.New("at least one membrane train is required")
	}
	registry := &Registry{states: map[string]State{}}
	for _, id := range trainIDs {
		if id == "" {
			return nil, errors.New("membrane train id is required")
		}
		registry.states[id] = State{TrainID: id, Phase: model.PhaseIdle, UpdatedAt: now.UTC()}
	}
	return registry, nil
}

func (r *Registry) UpdatePhase(trainID string, phase model.TrainPhase, now time.Time) error {
	if !phase.Valid() {
		return errors.New("invalid membrane phase")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[trainID]
	if !ok {
		return errors.New("membrane train not found")
	}
	state.Phase = phase
	state.UpdatedAt = now.UTC()
	r.states[trainID] = state
	return nil
}

func (r *Registry) UpdateQuality(trainID string, conductivity float64, revision uint64, now time.Time) error {
	if conductivity < 0 || revision == 0 {
		return errors.New("valid conductivity and revision are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[trainID]
	if !ok {
		return errors.New("membrane train not found")
	}
	if revision < state.QualityRevision {
		return errors.New("quality revision is stale")
	}
	state.Conductivity = conductivity
	state.QualityRevision = revision
	state.UpdatedAt = now.UTC()
	r.states[trainID] = state
	return nil
}

func (r *Registry) UpdateDifferential(trainID string, differential float64, now time.Time) (State, error) {
	if differential < 0 {
		return State{}, errors.New("differential pressure cannot be negative")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[trainID]
	if !ok {
		return State{}, errors.New("membrane train not found")
	}
	state.DifferentialBar = differential
	state.FoulingIndex = calculateFouling(differential, state.Conductivity)
	state.UpdatedAt = now.UTC()
	r.states[trainID] = state
	return state, nil
}

func (r *Registry) State(trainID string) (State, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	state, ok := r.states[trainID]
	return state, ok
}

func (r *Registry) States() []State {
	r.mu.RLock()
	defer r.mu.RUnlock()
	states := make([]State, 0, len(r.states))
	for _, state := range r.states {
		states = append(states, state)
	}
	sort.Slice(states, func(i, j int) bool { return states[i].TrainID < states[j].TrainID })
	return states
}

func calculateFouling(differential, conductivity float64) float64 {
	qualityFactor := conductivity / 1000
	if qualityFactor < 0.1 {
		qualityFactor = 0.1
	}
	return differential * qualityFactor
}
