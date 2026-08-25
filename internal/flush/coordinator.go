package flush

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/model"
)

type Phase string

const (
	PhasePreparing   Phase = "preparing"
	PhaseCirculating Phase = "circulating"
	PhaseSoaking     Phase = "soaking"
	PhaseRinsing     Phase = "rinsing"
	PhaseComplete    Phase = "complete"
	PhaseAborted     Phase = "aborted"
)

type Cycle struct {
	ID          uuid.UUID `json:"id"`
	TrainID     string    `json:"train_id"`
	Phase       Phase     `json:"phase"`
	StartedAt   time.Time `json:"started_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
	Failure     string    `json:"failure,omitempty"`
}

type Coordinator struct {
	mu      sync.RWMutex
	cycles  map[uuid.UUID]Cycle
	active  map[string]uuid.UUID
	soaks   *SoakManager
	barrier *CompletionBarrier
	clock   func() time.Time
}

func NewCoordinator(soaks *SoakManager, barrier *CompletionBarrier, clock func() time.Time) *Coordinator {
	if clock == nil {
		clock = time.Now
	}
	return &Coordinator{cycles: map[uuid.UUID]Cycle{}, active: map[string]uuid.UUID{}, soaks: soaks, barrier: barrier, clock: clock}
}

func (c *Coordinator) Begin(trainID string) (Cycle, error) {
	if trainID == "" {
		return Cycle{}, errors.New("train id is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.active[trainID]; ok {
		return Cycle{}, errors.New("train already has an active flush")
	}
	now := c.clock().UTC()
	cycle := Cycle{ID: uuid.New(), TrainID: trainID, Phase: PhasePreparing, StartedAt: now, UpdatedAt: now}
	c.cycles[cycle.ID] = cycle
	c.active[trainID] = cycle.ID
	return cycle, nil
}

func (c *Coordinator) Advance(cycleID uuid.UUID, next Phase) (Cycle, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cycle, ok := c.cycles[cycleID]
	if !ok {
		return Cycle{}, errors.New("flush cycle not found")
	}
	if !validTransition(cycle.Phase, next) {
		return Cycle{}, errors.New("flush phase transition is not allowed")
	}
	cycle.Phase = next
	cycle.UpdatedAt = c.clock().UTC()
	c.cycles[cycleID] = cycle
	return cycle, nil
}

func (c *Coordinator) StartSoak(cycleID uuid.UUID, duration time.Duration) (Cycle, model.SoakState, error) {
	cycle, err := c.Advance(cycleID, PhaseSoaking)
	if err != nil {
		return Cycle{}, model.SoakState{}, err
	}
	state, err := c.soaks.Start(cycle.TrainID, cycle.ID, duration)
	return cycle, state, err
}

func (c *Coordinator) Finish(cycleID uuid.UUID, valveAccepted bool, valveSequence uint64) (Cycle, CompletionEvidence, error) {
	c.mu.RLock()
	cycle, ok := c.cycles[cycleID]
	c.mu.RUnlock()
	if !ok || cycle.Phase != PhaseRinsing {
		return Cycle{}, CompletionEvidence{}, errors.New("flush cycle is not rinsing")
	}
	evidence, err := c.barrier.Complete(cycle.TrainID, cycleID, valveAccepted, valveSequence)
	if err != nil {
		return Cycle{}, CompletionEvidence{}, err
	}
	c.mu.Lock()
	cycle.Phase = PhaseComplete
	cycle.UpdatedAt = c.clock().UTC()
	cycle.CompletedAt = cycle.UpdatedAt
	c.cycles[cycleID] = cycle
	delete(c.active, cycle.TrainID)
	c.mu.Unlock()
	return cycle, evidence, nil
}

func (c *Coordinator) Abort(cycleID uuid.UUID, reason string) (Cycle, error) {
	if reason == "" {
		return Cycle{}, errors.New("abort reason is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	cycle, ok := c.cycles[cycleID]
	if !ok {
		return Cycle{}, errors.New("flush cycle not found")
	}
	cycle.Phase = PhaseAborted
	cycle.Failure = reason
	cycle.UpdatedAt = c.clock().UTC()
	c.cycles[cycleID] = cycle
	delete(c.active, cycle.TrainID)
	return cycle, nil
}

func (c *Coordinator) Cycles() []Cycle {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cycles := make([]Cycle, 0, len(c.cycles))
	for _, cycle := range c.cycles {
		cycles = append(cycles, cycle)
	}
	sort.Slice(cycles, func(i, j int) bool { return cycles[i].StartedAt.Before(cycles[j].StartedAt) })
	return cycles
}

func validTransition(current, next Phase) bool {
	transitions := map[Phase]map[Phase]bool{
		PhasePreparing:   {PhaseCirculating: true, PhaseAborted: true},
		PhaseCirculating: {PhaseSoaking: true, PhaseRinsing: true, PhaseAborted: true},
		PhaseSoaking:     {PhaseRinsing: true, PhaseAborted: true},
		PhaseRinsing:     {PhaseComplete: true, PhaseAborted: true},
	}
	return transitions[current][next]
}
