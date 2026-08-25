package pump

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type EnergySnapshot struct {
	DeviceID   string
	Efficiency float64
	BypassOpen bool
}

type EnergyReader interface {
	SnapshotForPump(trainID string) EnergySnapshot
}

type CoordinationHook interface {
	Reach(component string)
}

type Controller struct {
	mu     sync.Mutex
	store  *StateStore
	energy EnergyReader
	hook   CoordinationHook
	clock  func() time.Time
}

func NewController(store *StateStore, clock func() time.Time) *Controller {
	if clock == nil {
		clock = time.Now
	}
	return &Controller{store: store, clock: clock}
}

func (c *Controller) BindEnergy(reader EnergyReader) {
	c.mu.Lock()
	c.energy = reader
	c.mu.Unlock()
}

func (c *Controller) BindCoordinationHook(hook CoordinationHook) {
	c.mu.Lock()
	c.hook = hook
	c.mu.Unlock()
}

func (c *Controller) Start(deviceID, trainID string, targetBar float64, epoch uint64) (State, error) {
	if trainID == "" || targetBar <= 0 || epoch == 0 {
		return State{}, errors.New("train, target and epoch are required")
	}
	energy := EnergySnapshot{Efficiency: 1}
	c.mu.Lock()
	defer c.mu.Unlock()
	reader := c.energy
	hook := c.hook
	if hook != nil {
		hook.Reach("pump")
	}
	if reader != nil {
		energy = reader.SnapshotForPump(trainID)
	}
	if energy.BypassOpen && energy.Efficiency < 0.2 {
		return State{}, errors.New("energy recovery bypass is not ready for pressurization")
	}
	state, ok := c.store.Get(deviceID)
	if !ok {
		return State{}, errors.New("pump not found")
	}
	if state.Running && state.TrainID != trainID {
		return State{}, errors.New("pump is assigned to another train")
	}
	state.TrainID = trainID
	state.TargetBar = targetBar
	state.Epoch = epoch
	state.Running = true
	state.Fault = ""
	state.UpdatedAt = c.clock().UTC()
	if err := c.store.Put(state); err != nil {
		return State{}, err
	}
	return state, nil
}

func (c *Controller) Stop(deviceID string, epoch uint64) (State, error) {
	state, ok := c.store.Get(deviceID)
	if !ok {
		return State{}, errors.New("pump not found")
	}
	if epoch < state.Epoch {
		return State{}, errors.New("stop epoch is stale")
	}
	state.Running = false
	state.TargetBar = 0
	state.ActualBar = 0
	state.Epoch = epoch
	state.UpdatedAt = c.clock().UTC()
	if err := c.store.Put(state); err != nil {
		return State{}, err
	}
	return state, nil
}

func (c *Controller) Feedback(deviceID string, actualBar float64, epoch uint64, fault string) (State, error) {
	if actualBar < 0 {
		return State{}, errors.New("actual pressure cannot be negative")
	}
	state, ok := c.store.Get(deviceID)
	if !ok {
		return State{}, errors.New("pump not found")
	}
	if epoch != state.Epoch {
		return State{}, fmt.Errorf("pump feedback epoch %d does not match %d", epoch, state.Epoch)
	}
	state.ActualBar = actualBar
	state.Fault = fault
	state.UpdatedAt = c.clock().UTC()
	if fault != "" {
		state.Running = false
	}
	if err := c.store.Put(state); err != nil {
		return State{}, err
	}
	return state, nil
}

func (c *Controller) Snapshot(deviceID string) State {
	c.mu.Lock()
	defer c.mu.Unlock()
	state, _ := c.store.Get(deviceID)
	return state
}
