package flush

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/quality"
)

type CompletionEvidence struct {
	TrainID       string             `json:"train_id"`
	CycleID       uuid.UUID          `json:"cycle_id"`
	ValveAccepted bool               `json:"valve_accepted"`
	ValveSequence uint64             `json:"valve_sequence"`
	Rinse         quality.RinseProof `json:"rinse"`
	CompletedAt   time.Time          `json:"completed_at"`
}

type CompletionBarrier struct {
	mu            sync.RWMutex
	rinses        *quality.RinseRegistry
	minimumVolume float64
	completed     map[uuid.UUID]CompletionEvidence
	clock         func() time.Time
}

func NewCompletionBarrier(rinses *quality.RinseRegistry, minimumVolume float64, clock func() time.Time) (*CompletionBarrier, error) {
	if rinses == nil || minimumVolume <= 0 {
		return nil, errors.New("rinse registry and minimum volume are required")
	}
	if clock == nil {
		clock = time.Now
	}
	return &CompletionBarrier{rinses: rinses, minimumVolume: minimumVolume, completed: map[uuid.UUID]CompletionEvidence{}, clock: clock}, nil
}

func (b *CompletionBarrier) Complete(trainID string, cycleID uuid.UUID, valveAccepted bool, valveSequence uint64) (CompletionEvidence, error) {
	if trainID == "" || cycleID == uuid.Nil || !valveAccepted || valveSequence == 0 {
		return CompletionEvidence{}, errors.New("accepted valve evidence is required")
	}
	rinse, ok := b.rinses.Get(cycleID)
	if !ok {
		return CompletionEvidence{}, errors.New("current flush cycle has no rinse proof")
	}
	if rinse.TrainID != trainID || rinse.CycleID != cycleID {
		return CompletionEvidence{}, errors.New("current flush cycle has no rinse proof")
	}
	if rinse.ValveSequence == 0 {
		rinse.ValveSequence = valveSequence
	}
	if !rinse.Ready(b.minimumVolume) {
		return CompletionEvidence{}, errors.New("rinse displacement sampling is not stable and persisted")
	}
	evidence := CompletionEvidence{TrainID: trainID, CycleID: cycleID, ValveAccepted: true, ValveSequence: valveSequence, Rinse: rinse, CompletedAt: b.clock().UTC()}
	b.mu.Lock()
	b.completed[cycleID] = evidence
	b.mu.Unlock()
	return evidence, nil
}
