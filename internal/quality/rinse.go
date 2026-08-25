package quality

import (
	"errors"
	"sync"

	"github.com/google/uuid"
)

type RinseProof struct {
	TrainID       string      `json:"train_id"`
	CycleID       uuid.UUID   `json:"cycle_id"`
	VolumeLiters  float64     `json:"volume_liters"`
	Quality       WindowProof `json:"quality"`
	ValveSequence uint64      `json:"valve_sequence"`
}

func (p RinseProof) Ready(minimumVolume float64) bool {
	return p.TrainID != "" &&
		p.CycleID != uuid.Nil &&
		p.ValveSequence > 0 &&
		p.VolumeLiters >= minimumVolume &&
		p.Quality.Qualified &&
		p.Quality.Persisted
}

type RinseRegistry struct {
	mu     sync.RWMutex
	proofs map[uuid.UUID]RinseProof
}

func NewRinseRegistry() *RinseRegistry {
	return &RinseRegistry{proofs: map[uuid.UUID]RinseProof{}}
}

func (r *RinseRegistry) Put(proof RinseProof) error {
	if proof.TrainID == "" || proof.CycleID == uuid.Nil {
		return errors.New("rinse train and cycle are required")
	}
	if proof.Quality.TrainID != proof.TrainID {
		return errors.New("rinse quality belongs to another train")
	}
	r.mu.Lock()
	r.proofs[proof.CycleID] = proof
	r.mu.Unlock()
	return nil
}

func (r *RinseRegistry) Get(cycleID uuid.UUID) (RinseProof, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	proof, ok := r.proofs[cycleID]
	return proof, ok
}
