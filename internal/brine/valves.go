package brine

import (
	"errors"
	"sync"
	"time"
)

type ValveDriver interface {
	Move(valveID string, open bool) error
}

type MemoryDriver struct {
	mu       sync.Mutex
	failures map[string]error
	states   map[string]bool
}

func NewMemoryDriver() *MemoryDriver {
	return &MemoryDriver{failures: map[string]error{}, states: map[string]bool{}}
}

func (d *MemoryDriver) Move(valveID string, open bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.failures[valveID]; err != nil {
		return err
	}
	d.states[valveID] = open
	return nil
}

func (d *MemoryDriver) Fail(valveID string, err error) {
	d.mu.Lock()
	if err == nil {
		delete(d.failures, valveID)
	} else {
		d.failures[valveID] = err
	}
	d.mu.Unlock()
}

func (d *MemoryDriver) State(valveID string) (bool, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	value, ok := d.states[valveID]
	return value, ok
}

type ValveController struct {
	store  *Store
	driver ValveDriver
	clock  func() time.Time
}

func NewValveController(store *Store, driver ValveDriver, clock func() time.Time) *ValveController {
	if clock == nil {
		clock = time.Now
	}
	return &ValveController{store: store, driver: driver, clock: clock}
}

func (c *ValveController) Set(trainID string, open bool) (State, error) {
	state, ok := c.store.Get(trainID)
	if !ok {
		return State{}, errors.New("brine train not found")
	}
	if err := c.driver.Move(state.ValveID, open); err != nil {
		state.Fault = err.Error()
		state.Sequence++
		state.UpdatedAt = c.clock().UTC()
		if storeErr := c.store.Put(state); storeErr != nil {
			return State{}, errors.Join(err, storeErr)
		}
		return state, nil
	}
	state.Open = open
	state.Fault = ""
	state.Sequence++
	state.UpdatedAt = c.clock().UTC()
	if err := c.store.Put(state); err != nil {
		return State{}, err
	}
	return state, nil
}

func (c *ValveController) SafeOpen(trainID string) (State, error) {
	return c.Set(trainID, true)
}

func (c *ValveController) States() []State {
	return c.store.States()
}
