package intake

import (
	"errors"
	"sync"

	"github.com/google/uuid"
)

type ReservationIndex struct {
	mu      sync.RWMutex
	byCycle map[uuid.UUID]Reservation
	byTrain map[string]uuid.UUID
}

func NewReservationIndex() *ReservationIndex {
	return &ReservationIndex{byCycle: map[uuid.UUID]Reservation{}, byTrain: map[string]uuid.UUID{}}
}

func (i *ReservationIndex) Put(reservation Reservation) error {
	if reservation.ID == uuid.Nil || reservation.CycleID == uuid.Nil || reservation.TrainID == "" {
		return errors.New("complete reservation identity is required")
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if existingCycle, ok := i.byTrain[reservation.TrainID]; ok && existingCycle != reservation.CycleID {
		return errors.New("train already has an active intake reservation")
	}
	i.byCycle[reservation.CycleID] = reservation
	i.byTrain[reservation.TrainID] = reservation.CycleID
	return nil
}

func (i *ReservationIndex) Remove(cycleID uuid.UUID) (Reservation, bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	reservation, ok := i.byCycle[cycleID]
	if !ok {
		return Reservation{}, false
	}
	delete(i.byCycle, cycleID)
	if i.byTrain[reservation.TrainID] == cycleID {
		delete(i.byTrain, reservation.TrainID)
	}
	return reservation, true
}
