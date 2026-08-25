package pretreat

import "errors"

type BackwashService struct {
	bank   *FilterBank
	proofs *ProofStore
}

func NewBackwashService(bank *FilterBank, proofs *ProofStore) *BackwashService {
	return &BackwashService{bank: bank, proofs: proofs}
}

func (s *BackwashService) Begin(filterID string) (FilterState, error) {
	if filterID == "" {
		return FilterState{}, errors.New("filter id is required")
	}
	state, err := s.bank.BeginBackwash(filterID)
	if err != nil {
		return FilterState{}, err
	}
	s.proofs.Invalidate(filterID, state.Revision)
	return state, nil
}

func (s *BackwashService) Complete(filterID string) (FilterState, error) {
	return s.bank.CompleteBackwash(filterID)
}

func (s *BackwashService) Eligible(filterID string) (Proof, bool) {
	state, ok := s.bank.State(filterID)
	if !ok || state.Backwashing || !state.Available {
		return Proof{}, false
	}
	return s.proofs.Current(state)
}

func (s *BackwashService) Submit(filterID string, windowRevision uint64, turbidity float64, limit float64, persisted bool) (Proof, error) {
	state, ok := s.bank.State(filterID)
	if !ok {
		return Proof{}, errors.New("filter not found")
	}
	if state.Backwashing {
		return Proof{}, errors.New("cannot qualify a filter during backwash")
	}
	return s.proofs.Put(state, windowRevision, turbidity, turbidity <= limit, persisted)
}

func (s *BackwashService) States() []FilterState {
	return s.bank.States()
}

func (s *BackwashService) Proofs() []Proof {
	return s.proofs.Snapshot()
}
