package product

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Slot struct {
	ID         uuid.UUID `json:"id"`
	TrainID    string    `json:"train_id"`
	CycleID    uuid.UUID `json:"cycle_id"`
	Connected  bool      `json:"connected"`
	ReservedAt time.Time `json:"reserved_at"`
}

type ManifoldSnapshot struct {
	Capacity int    `json:"capacity"`
	Used     int    `json:"used"`
	Slots    []Slot `json:"slots"`
}

type Manifold struct {
	mu       sync.RWMutex
	capacity int
	slots    map[uuid.UUID]Slot
	clock    func() time.Time
}

func NewManifold(capacity int, clock func() time.Time) (*Manifold, error) {
	if capacity < 1 {
		return nil, errors.New("manifold capacity must be positive")
	}
	if clock == nil {
		clock = time.Now
	}
	return &Manifold{capacity: capacity, slots: map[uuid.UUID]Slot{}, clock: clock}, nil
}

func (m *Manifold) Reserve(trainID string, cycleID uuid.UUID) (Slot, error) {
	if trainID == "" || cycleID == uuid.Nil {
		return Slot{}, errors.New("train and cycle are required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, slot := range m.slots {
		if slot.CycleID == cycleID {
			return slot, nil
		}
		if slot.TrainID == trainID {
			return Slot{}, errors.New("train already owns a manifold slot")
		}
	}
	if len(m.slots) >= m.capacity {
		return Slot{}, errors.New("manifold full")
	}
	slot := Slot{ID: uuid.New(), TrainID: trainID, CycleID: cycleID, ReservedAt: m.clock().UTC()}
	m.slots[slot.ID] = slot
	return slot, nil
}

func (m *Manifold) Connect(slotID uuid.UUID) (Slot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	slot, ok := m.slots[slotID]
	if !ok {
		return Slot{}, errors.New("manifold slot not found")
	}
	slot.Connected = true
	m.slots[slotID] = slot
	return slot, nil
}

func (m *Manifold) Release(slotID uuid.UUID, cycleID uuid.UUID) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	slot, ok := m.slots[slotID]
	if !ok || slot.CycleID != cycleID || !slot.Connected {
		return false
	}
	delete(m.slots, slotID)
	return true
}

func (m *Manifold) Snapshot() ManifoldSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	slots := make([]Slot, 0, len(m.slots))
	for _, slot := range m.slots {
		slots = append(slots, slot)
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i].TrainID < slots[j].TrainID })
	return ManifoldSnapshot{Capacity: m.capacity, Used: len(slots), Slots: slots}
}
