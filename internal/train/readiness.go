package train

import (
	"errors"

	"github.com/wyw14/cry-118/internal/membrane"
	"github.com/wyw14/cry-118/internal/pretreat"
)

type ReadinessDecision struct {
	Ready      bool           `json:"ready"`
	Reason     string         `json:"reason,omitempty"`
	Proof      pretreat.Proof `json:"proof"`
	Isolations []string       `json:"isolations"`
}

type Readiness struct {
	pretreatment *pretreat.BackwashService
	isolations   *membrane.IsolationStore
}

func NewReadiness(pretreatment *pretreat.BackwashService, isolations *membrane.IsolationStore) *Readiness {
	return &Readiness{pretreatment: pretreatment, isolations: isolations}
}

func (r *Readiness) Evaluate(trainID, filterID string) ReadinessDecision {
	decision := ReadinessDecision{}
	if r.isolations != nil {
		active := r.isolations.Active(trainID)
		for _, isolation := range active {
			decision.Isolations = append(decision.Isolations, isolation.Owner+":"+isolation.Reason)
		}
		if len(active) > 0 {
			decision.Reason = "train is isolated"
			return decision
		}
	}
	if r.pretreatment == nil {
		decision.Reason = "pretreatment service is unavailable"
		return decision
	}
	proof, ok := r.pretreatment.Eligible(filterID)
	if !ok {
		decision.Reason = "pretreatment proof is not current and qualified"
		return decision
	}
	decision.Ready = true
	decision.Proof = proof
	return decision
}

func (r *Readiness) Require(trainID, filterID string) (pretreat.Proof, error) {
	decision := r.Evaluate(trainID, filterID)
	if !decision.Ready {
		return pretreat.Proof{}, errors.New(decision.Reason)
	}
	return decision.Proof, nil
}
