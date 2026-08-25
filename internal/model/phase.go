package model

import "fmt"

type TrainPhase string

const (
	PhaseIdle         TrainPhase = "idle"
	PhasePriming      TrainPhase = "priming"
	PhasePressurizing TrainPhase = "pressurizing"
	PhaseProducing    TrainPhase = "producing"
	PhaseFlushing     TrainPhase = "flushing"
	PhaseFailed       TrainPhase = "failed"
	PhaseIsolated     TrainPhase = "isolated"
)

var phaseTransitions = map[TrainPhase]map[TrainPhase]bool{
	PhaseIdle:         {PhasePriming: true, PhaseIsolated: true},
	PhasePriming:      {PhasePressurizing: true, PhaseFailed: true, PhaseIsolated: true},
	PhasePressurizing: {PhaseProducing: true, PhaseFailed: true, PhaseIsolated: true},
	PhaseProducing:    {PhaseFlushing: true, PhaseFailed: true, PhaseIsolated: true},
	PhaseFlushing:     {PhaseIdle: true, PhaseFailed: true, PhaseIsolated: true},
	PhaseFailed:       {PhaseIdle: true, PhaseIsolated: true},
	PhaseIsolated:     {PhaseIdle: true},
}

func (p TrainPhase) Valid() bool {
	_, ok := phaseTransitions[p]
	return ok
}

func (p TrainPhase) CanTransition(next TrainPhase) bool {
	return phaseTransitions[p][next]
}

func (p TrainPhase) RequireTransition(next TrainPhase) error {
	if !p.Valid() || !next.Valid() {
		return fmt.Errorf("unknown phase transition %q to %q", p, next)
	}
	if !p.CanTransition(next) {
		return fmt.Errorf("phase transition %s to %s is not allowed", p, next)
	}
	return nil
}

func (p TrainPhase) TerminalBarrier() bool {
	return p == PhaseIsolated
}

func AllPhases() []TrainPhase {
	return []TrainPhase{
		PhaseIdle,
		PhasePriming,
		PhasePressurizing,
		PhaseProducing,
		PhaseFlushing,
		PhaseFailed,
		PhaseIsolated,
	}
}
