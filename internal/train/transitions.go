package train

import (
	"errors"
	"time"

	"github.com/wyw14/cry-118/internal/membrane"
	"github.com/wyw14/cry-118/internal/model"
	"github.com/wyw14/cry-118/internal/product"
)

type Transitions struct {
	membranes *membrane.Registry
	permits   *product.PermitStore
	manifold  *product.Manifold
	clock     func() time.Time
}

func NewTransitions(membranes *membrane.Registry, permits *product.PermitStore, manifold *product.Manifold, clock func() time.Time) *Transitions {
	if clock == nil {
		clock = time.Now
	}
	return &Transitions{membranes: membranes, permits: permits, manifold: manifold, clock: clock}
}

func (t *Transitions) Producing(train model.Train, slot product.Slot, switchResult product.SwitchResult, qualityRevision uint64) (model.Train, error) {
	if !switchResult.Product.Open {
		return model.Train{}, errors.New("product and brine valves are not in a safe position")
	}
	if slot.CycleID != train.CycleID || slot.TrainID != train.ID {
		return model.Train{}, errors.New("manifold slot does not belong to train cycle")
	}
	_, err := t.manifold.Connect(slot.ID)
	if err != nil {
		return model.Train{}, err
	}
	if _, err := t.permits.Grant(train.ID, train.CycleID, qualityRevision, switchResult.Product.Sequence); err != nil {
		return model.Train{}, err
	}
	producing, err := train.Transition(model.PhaseProducing, t.clock())
	if err != nil {
		return model.Train{}, err
	}
	if err := t.membranes.UpdatePhase(train.ID, producing.Phase, t.clock()); err != nil {
		return model.Train{}, err
	}
	return producing, nil
}

func (t *Transitions) Failed(train model.Train, reason string) (model.Train, error) {
	if reason == "" {
		return model.Train{}, errors.New("failure reason is required")
	}
	t.permits.Revoke(train.ID, reason)
	failed, err := train.Transition(model.PhaseFailed, t.clock())
	if err != nil {
		return model.Train{}, err
	}
	if err := t.membranes.UpdatePhase(train.ID, failed.Phase, t.clock()); err != nil {
		return model.Train{}, err
	}
	return failed, nil
}
