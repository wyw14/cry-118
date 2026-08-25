package energy

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-118/internal/pump"
)

type PumpReader interface {
	Snapshot(deviceID string) pump.State
}

type Feedback struct {
	DeviceID   string
	TrainID    string
	Efficiency float64
	Epoch      uint64
	ObservedAt time.Time
}

type Listener struct {
	mu    sync.Mutex
	store *StateStore
	pumps PumpReader
	hook  pump.CoordinationHook
	clock func() time.Time
}

func (l *Listener) BindCoordinationHook(hook pump.CoordinationHook) {
	l.mu.Lock()
	l.hook = hook
	l.mu.Unlock()
}

func NewListener(store *StateStore, pumps PumpReader, clock func() time.Time) *Listener {
	if clock == nil {
		clock = time.Now
	}
	return &Listener{store: store, pumps: pumps, clock: clock}
}

func (l *Listener) Apply(feedback Feedback) (State, error) {
	if feedback.DeviceID == "" || feedback.TrainID == "" || feedback.Efficiency < 0 || feedback.Efficiency > 1 {
		return State{}, errors.New("invalid energy feedback")
	}
	pumpState := pump.State{}
	l.mu.Lock()
	defer l.mu.Unlock()
	reader := l.pumps
	hook := l.hook
	if hook != nil {
		hook.Reach("energy")
	}
	if reader != nil {
		pumpState = reader.Snapshot("hp-" + feedback.TrainID)
	}
	state, ok := l.store.Get(feedback.DeviceID)
	if !ok {
		return State{}, errors.New("energy recovery device not found")
	}
	if feedback.Epoch != state.Epoch {
		return State{}, errors.New("energy feedback epoch is stale")
	}
	state.Efficiency = feedback.Efficiency
	state.UpdatedAt = l.clock().UTC()
	if pumpState.ActualBar > 0 && feedback.Efficiency < 0.3 {
		state.BypassOpen = true
	}
	if err := l.store.Put(state); err != nil {
		return State{}, err
	}
	return state, nil
}

func (l *Listener) SnapshotForPump(trainID string) pump.EnergySnapshot {
	l.mu.Lock()
	defer l.mu.Unlock()
	state, ok := l.store.ForTrain(trainID)
	if !ok {
		return pump.EnergySnapshot{Efficiency: 1}
	}
	return pump.EnergySnapshot{DeviceID: state.DeviceID, Efficiency: state.Efficiency, BypassOpen: state.BypassOpen}
}
