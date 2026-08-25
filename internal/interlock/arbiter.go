package interlock

import (
	"sort"
	"time"

	"github.com/wyw14/cry-118/internal/model"
)

type Severity string

const (
	SeverityNotice Severity = "notice"
	SeverityBlock  Severity = "block"
	SeverityTrip   Severity = "trip"
)

type Decision struct {
	TrainID   string    `json:"train_id"`
	Allowed   bool      `json:"allowed"`
	Severity  Severity  `json:"severity"`
	Reasons   []string  `json:"reasons"`
	DecidedAt time.Time `json:"decided_at"`
}

type Policy struct {
	MaximumDifferential     float64
	MaximumPressure         float64
	MinimumEnergyEfficiency float64
}

type Arbiter struct {
	policy Policy
	clock  func() time.Time
}

func NewArbiter(policy Policy, clock func() time.Time) *Arbiter {
	if clock == nil {
		clock = time.Now
	}
	return &Arbiter{policy: policy, clock: clock}
}

func (a *Arbiter) Evaluate(facts Facts) Decision {
	decision := Decision{TrainID: facts.TrainID, Allowed: true, Severity: SeverityNotice, DecidedAt: a.clock().UTC()}
	if len(facts.Isolations) > 0 {
		decision.Allowed = false
		decision.Severity = SeverityBlock
		decision.Reasons = append(decision.Reasons, facts.Isolations...)
	}
	if facts.Membrane.DifferentialBar >= a.policy.MaximumDifferential {
		decision.Allowed = false
		decision.Severity = SeverityTrip
		decision.Reasons = append(decision.Reasons, "membrane differential pressure exceeds trip limit")
	}
	if facts.Pump.ActualBar >= a.policy.MaximumPressure {
		decision.Allowed = false
		decision.Severity = SeverityTrip
		decision.Reasons = append(decision.Reasons, "high pressure pump exceeds trip limit")
	}
	if facts.Energy.Active && facts.Energy.Efficiency < a.policy.MinimumEnergyEfficiency {
		decision.Allowed = false
		if decision.Severity != SeverityTrip {
			decision.Severity = SeverityBlock
		}
		decision.Reasons = append(decision.Reasons, "energy recovery efficiency is below operating limit")
	}
	if facts.Product.Open && facts.Brine.Open {
		decision.Allowed = false
		decision.Severity = SeverityTrip
		decision.Reasons = append(decision.Reasons, "product and brine valves expose an invalid flow path")
	}
	if facts.Membrane.Phase == model.PhaseProducing && !facts.Product.Open {
		decision.Allowed = false
		decision.Severity = SeverityTrip
		decision.Reasons = append(decision.Reasons, "producing train has no open product path")
	}
	sort.Strings(decision.Reasons)
	return decision
}
