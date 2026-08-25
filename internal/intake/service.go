package intake

import (
	"time"

	"github.com/google/uuid"
)

type Service struct {
	pool  *CapacityPool
	index *ReservationIndex
	clock func() time.Time
}

func NewService(pool *CapacityPool, clock func() time.Time) *Service {
	if clock == nil {
		clock = time.Now
	}
	return &Service{pool: pool, index: NewReservationIndex(), clock: clock}
}

func (s *Service) Admit(trainID string, cycleID uuid.UUID, flow float64) (Reservation, error) {
	reservation, err := s.pool.Reserve(trainID, cycleID, flow, s.clock())
	if err != nil {
		return Reservation{}, err
	}
	if err := s.index.Put(reservation); err != nil {
		s.pool.Release(reservation.ID)
		return Reservation{}, err
	}
	return reservation, nil
}

func (s *Service) Release(cycleID uuid.UUID) bool {
	reservation, ok := s.index.Remove(cycleID)
	if !ok {
		return false
	}
	return s.pool.Release(reservation.ID)
}

func (s *Service) Snapshot() CapacitySnapshot {
	return s.pool.Snapshot()
}
