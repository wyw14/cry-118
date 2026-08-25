package train

import (
	"errors"
	"time"

	"github.com/wyw14/cry-118/internal/model"
)

type Recovery struct {
	coordinator *Coordinator
	clock       func() time.Time
}

func NewRecovery(coordinator *Coordinator, clock func() time.Time) *Recovery {
	if clock == nil {
		clock = time.Now
	}
	return &Recovery{coordinator: coordinator, clock: clock}
}

func (r *Recovery) Restore(snapshot model.SystemSnapshot) error {
	trains := make([]model.Train, 0, len(snapshot.Trains))
	for _, train := range snapshot.Trains {
		if err := train.Validate(); err != nil {
			return err
		}
		trains = append(trains, train)
	}
	return r.coordinator.Restore(trains)
}

func (r *Recovery) Reconcile(trainID string) (model.Train, error) {
	train, ok := r.coordinator.Get(trainID)
	if !ok {
		return model.Train{}, errors.New("train not found")
	}
	if train.Phase == model.PhasePressurizing && train.PressureBar == 0 {
		failed, err := train.Transition(model.PhaseFailed, r.clock())
		if err != nil {
			return model.Train{}, err
		}
		if err := r.coordinator.Save(failed); err != nil {
			return model.Train{}, err
		}
		return failed, nil
	}
	return train, nil
}
