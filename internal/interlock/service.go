package interlock

import (
	"sync"
)

type Service struct {
	mu        sync.RWMutex
	source    *FactSource
	arbiter   *Arbiter
	decisions map[string]Decision
}

func NewService(source *FactSource, arbiter *Arbiter) *Service {
	return &Service{source: source, arbiter: arbiter, decisions: map[string]Decision{}}
}

func (s *Service) Evaluate(trainID, pumpID, energyID string) Decision {
	facts := s.source.Collect(trainID, pumpID, energyID)
	decision := s.arbiter.Evaluate(facts)
	s.mu.Lock()
	s.decisions[trainID] = decision
	s.mu.Unlock()
	return decision
}

func (s *Service) Decisions() []Decision {
	s.mu.RLock()
	defer s.mu.RUnlock()
	decisions := make([]Decision, 0, len(s.decisions))
	for _, decision := range s.decisions {
		decisions = append(decisions, decision)
	}
	return decisions
}
