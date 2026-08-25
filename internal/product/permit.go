package product

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Permit struct {
	ID              uuid.UUID `json:"id"`
	TrainID         string    `json:"train_id"`
	CycleID         uuid.UUID `json:"cycle_id"`
	QualityRevision uint64    `json:"quality_revision"`
	ValveSequence   uint64    `json:"valve_sequence"`
	GrantedAt       time.Time `json:"granted_at"`
	RevokedAt       time.Time `json:"revoked_at,omitempty"`
	Reason          string    `json:"reason,omitempty"`
}

func (p Permit) Active() bool {
	return p.ID != uuid.Nil && p.RevokedAt.IsZero()
}

type PermitStore struct {
	mu      sync.RWMutex
	permits map[string]Permit
	clock   func() time.Time
}

func NewPermitStore(clock func() time.Time) *PermitStore {
	if clock == nil {
		clock = time.Now
	}
	return &PermitStore{permits: map[string]Permit{}, clock: clock}
}

func (s *PermitStore) Grant(trainID string, cycleID uuid.UUID, qualityRevision, valveSequence uint64) (Permit, error) {
	if trainID == "" || cycleID == uuid.Nil || qualityRevision == 0 || valveSequence == 0 {
		return Permit{}, errors.New("complete permit evidence is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.permits[trainID]; ok && current.Active() && current.CycleID != cycleID {
		return Permit{}, errors.New("train has an active permit for another cycle")
	}
	permit := Permit{ID: uuid.New(), TrainID: trainID, CycleID: cycleID, QualityRevision: qualityRevision, ValveSequence: valveSequence, GrantedAt: s.clock().UTC()}
	s.permits[trainID] = permit
	return permit, nil
}

func (s *PermitStore) Revoke(trainID, reason string) (Permit, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	permit, ok := s.permits[trainID]
	if !ok || !permit.Active() {
		return Permit{}, false
	}
	permit.RevokedAt = s.clock().UTC()
	permit.Reason = reason
	s.permits[trainID] = permit
	return permit, true
}

func (s *PermitStore) SyncQualityRevision(trainID string, revision uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	permit, ok := s.permits[trainID]
	if !ok || !permit.Active() || permit.QualityRevision == revision {
		return false
	}
	permit.RevokedAt = s.clock().UTC()
	permit.Reason = "quality revision changed"
	s.permits[trainID] = permit
	return true
}

func (s *PermitStore) Current(trainID string) (Permit, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	permit, ok := s.permits[trainID]
	return permit, ok && permit.Active()
}

func (s *PermitStore) All() []Permit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	permits := make([]Permit, 0, len(s.permits))
	for _, permit := range s.permits {
		permits = append(permits, permit)
	}
	return permits
}
