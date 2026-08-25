package pretreat

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Proof struct {
	ID             uuid.UUID `json:"id"`
	FilterID       string    `json:"filter_id"`
	FilterRevision uint64    `json:"filter_revision"`
	WindowRevision uint64    `json:"window_revision"`
	Turbidity      float64   `json:"turbidity"`
	Qualified      bool      `json:"qualified"`
	Persisted      bool      `json:"persisted"`
	ObservedAt     time.Time `json:"observed_at"`
}

type ProofStore struct {
	mu     sync.RWMutex
	proofs map[string]Proof
	clock  func() time.Time
}

func NewProofStore(clock func() time.Time) *ProofStore {
	if clock == nil {
		clock = time.Now
	}
	return &ProofStore{proofs: map[string]Proof{}, clock: clock}
}

func (s *ProofStore) Put(filter FilterState, windowRevision uint64, turbidity float64, qualified, persisted bool) (Proof, error) {
	if filter.ID == "" || filter.Revision == 0 {
		return Proof{}, errors.New("filter identity and revision are required")
	}
	if windowRevision == 0 || turbidity < 0 {
		return Proof{}, errors.New("valid turbidity window is required")
	}
	proof := Proof{
		ID:             uuid.New(),
		FilterID:       filter.ID,
		FilterRevision: filter.Revision,
		WindowRevision: windowRevision,
		Turbidity:      turbidity,
		Qualified:      qualified,
		Persisted:      persisted,
		ObservedAt:     s.clock().UTC(),
	}
	s.mu.Lock()
	s.proofs[filter.ID] = proof
	s.mu.Unlock()
	return proof, nil
}

func (s *ProofStore) Current(filter FilterState) (Proof, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	proof, ok := s.proofs[filter.ID]
	if !ok || proof.FilterRevision != filter.Revision || !proof.Qualified || !proof.Persisted {
		return Proof{}, false
	}
	return proof, true
}

func (s *ProofStore) Invalidate(filterID string, revision uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	proof, ok := s.proofs[filterID]
	if !ok || proof.FilterRevision >= revision {
		return false
	}
	delete(s.proofs, filterID)
	return true
}

func (s *ProofStore) Snapshot() []Proof {
	s.mu.RLock()
	defer s.mu.RUnlock()
	proofs := make([]Proof, 0, len(s.proofs))
	for _, proof := range s.proofs {
		proofs = append(proofs, proof)
	}
	return proofs
}
