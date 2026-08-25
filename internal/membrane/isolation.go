package membrane

import (
	"errors"
	"sort"
	"sync"

	"github.com/wyw14/cry-118/internal/model"
)

type IsolationStore struct {
	mu       sync.RWMutex
	byTrain  map[string]map[string]model.Isolation
	revision uint64
}

func NewIsolationStore() *IsolationStore {
	return &IsolationStore{byTrain: map[string]map[string]model.Isolation{}, revision: 1}
}

func (s *IsolationStore) Add(isolation model.Isolation) (uint64, error) {
	if err := isolation.Validate(); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	owners := s.byTrain[isolation.TrainID]
	if owners == nil {
		owners = map[string]model.Isolation{}
		s.byTrain[isolation.TrainID] = owners
	}
	s.revision++
	isolation.Revision = s.revision
	owners[isolation.Key()] = isolation
	return s.revision, nil
}

func (s *IsolationStore) Release(trainID, owner, reason string) (uint64, error) {
	if trainID == "" || owner == "" || reason == "" {
		return 0, errors.New("train, owner and reason are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	owners := s.byTrain[trainID]
	if owners == nil {
		return s.revision, nil
	}
	key := owner + ":" + reason
	if _, ok := owners[key]; !ok {
		return s.revision, nil
	}
	delete(owners, key)
	if len(owners) == 0 {
		delete(s.byTrain, trainID)
	}
	s.revision++
	return s.revision, nil
}

func (s *IsolationStore) Active(trainID string) []model.Isolation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	owners := s.byTrain[trainID]
	result := make([]model.Isolation, 0, len(owners))
	for _, isolation := range owners {
		result = append(result, isolation)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Owner == result[j].Owner {
			return result[i].Reason < result[j].Reason
		}
		return result[i].Owner < result[j].Owner
	})
	return result
}

func (s *IsolationStore) Isolated(trainID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.byTrain[trainID]) > 0
}

func (s *IsolationStore) Restore(isolations []model.Isolation) error {
	for _, isolation := range isolations {
		if _, err := s.Add(isolation); err != nil {
			return err
		}
	}
	return nil
}
