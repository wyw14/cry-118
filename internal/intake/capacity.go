package intake

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Reservation struct {
	ID        uuid.UUID `json:"id"`
	TrainID   string    `json:"train_id"`
	CycleID   uuid.UUID `json:"cycle_id"`
	Flow      float64   `json:"flow"`
	CreatedAt time.Time `json:"created_at"`
}

type CapacitySnapshot struct {
	Total     float64       `json:"total"`
	Committed float64       `json:"committed"`
	Available float64       `json:"available"`
	Revision  uint64        `json:"revision"`
	Entries   []Reservation `json:"entries"`
}

type CapacityPool struct {
	mu           sync.Mutex
	total        float64
	revision     uint64
	reservations map[uuid.UUID]Reservation
}

func NewCapacityPool(total float64) (*CapacityPool, error) {
	if total <= 0 {
		return nil, errors.New("intake capacity must be positive")
	}
	return &CapacityPool{total: total, revision: 1, reservations: map[uuid.UUID]Reservation{}}, nil
}

func (p *CapacityPool) Reserve(trainID string, cycleID uuid.UUID, flow float64, now time.Time) (Reservation, error) {
	if trainID == "" || cycleID == uuid.Nil {
		return Reservation{}, errors.New("train and cycle are required")
	}
	if flow <= 0 {
		return Reservation{}, errors.New("flow must be positive")
	}
	// Validate and commit under a single lock acquisition so that concurrent
	// reservations cannot each observe headroom that the other is about to
	// consume. Releasing the lock between the capacity check and the insert
	// allowed two trains to both pass the check and oversubscribe the pool.
	p.mu.Lock()
	defer p.mu.Unlock()
	committed := p.committedLocked()
	if committed+flow > p.total {
		return Reservation{}, fmt.Errorf("intake capacity exceeded: requested %.2f, available %.2f", flow, p.total-committed)
	}
	reservation := Reservation{ID: uuid.New(), TrainID: trainID, CycleID: cycleID, Flow: flow, CreatedAt: now.UTC()}
	p.reservations[reservation.ID] = reservation
	p.revision++
	return reservation, nil
}

func (p *CapacityPool) Release(id uuid.UUID) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.reservations[id]; !ok {
		return false
	}
	delete(p.reservations, id)
	p.revision++
	return true
}

func (p *CapacityPool) Snapshot() CapacitySnapshot {
	p.mu.Lock()
	defer p.mu.Unlock()
	entries := make([]Reservation, 0, len(p.reservations))
	for _, reservation := range p.reservations {
		entries = append(entries, reservation)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].TrainID == entries[j].TrainID {
			return entries[i].CreatedAt.Before(entries[j].CreatedAt)
		}
		return entries[i].TrainID < entries[j].TrainID
	})
	committed := p.committedLocked()
	return CapacitySnapshot{Total: p.total, Committed: committed, Available: p.total - committed, Revision: p.revision, Entries: entries}
}

func (p *CapacityPool) committedLocked() float64 {
	committed := 0.0
	for _, reservation := range p.reservations {
		committed += reservation.Flow
	}
	return committed
}
