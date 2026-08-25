package membrane

import (
	"errors"
	"time"

	"github.com/wyw14/cry-118/internal/model"
)

type FoulingPolicy struct {
	WarningDifferential   float64
	IsolationDifferential float64
	MinimumSamples        int
}

type FoulingDecision struct {
	TrainID   string
	Warning   bool
	Isolate   bool
	Reason    string
	Evidence  []float64
	DecidedAt time.Time
}

type FoulingMonitor struct {
	policy  FoulingPolicy
	windows map[string][]float64
	clock   func() time.Time
}

func NewFoulingMonitor(policy FoulingPolicy, clock func() time.Time) (*FoulingMonitor, error) {
	if policy.WarningDifferential <= 0 || policy.IsolationDifferential <= policy.WarningDifferential || policy.MinimumSamples < 1 {
		return nil, errors.New("invalid fouling policy")
	}
	if clock == nil {
		clock = time.Now
	}
	return &FoulingMonitor{policy: policy, windows: map[string][]float64{}, clock: clock}, nil
}

func (m *FoulingMonitor) Observe(state State) FoulingDecision {
	window := append(m.windows[state.TrainID], state.DifferentialBar)
	if len(window) > m.policy.MinimumSamples {
		window = append([]float64(nil), window[len(window)-m.policy.MinimumSamples:]...)
	}
	m.windows[state.TrainID] = window
	decision := FoulingDecision{TrainID: state.TrainID, Evidence: append([]float64(nil), window...), DecidedAt: m.clock().UTC()}
	if len(window) < m.policy.MinimumSamples {
		return decision
	}
	allWarning := true
	allIsolation := true
	for _, value := range window {
		allWarning = allWarning && value >= m.policy.WarningDifferential
		allIsolation = allIsolation && value >= m.policy.IsolationDifferential
	}
	decision.Warning = allWarning
	decision.Isolate = allIsolation
	if decision.Isolate {
		decision.Reason = "sustained differential pressure"
	} else if decision.Warning {
		decision.Reason = "rising differential pressure"
	}
	return decision
}

func (m *FoulingMonitor) Isolation(decision FoulingDecision, revision uint64) (model.Isolation, bool) {
	if !decision.Isolate {
		return model.Isolation{}, false
	}
	return model.Isolation{
		TrainID:  decision.TrainID,
		Owner:    "membrane.fouling",
		Reason:   decision.Reason,
		Since:    decision.DecidedAt,
		Revision: revision,
	}, true
}

func (m *FoulingMonitor) Reset(trainID string) {
	delete(m.windows, trainID)
}
