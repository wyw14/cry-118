package product

import (
	"errors"
	"sync"
	"time"
)

type ValveState struct {
	TrainID   string    `json:"train_id"`
	ValveID   string    `json:"valve_id"`
	Open      bool      `json:"open"`
	Sequence  uint64    `json:"sequence"`
	Fault     string    `json:"fault,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ValveDriver interface {
	Move(valveID string, open bool) error
}

type MemoryValveDriver struct {
	mu       sync.Mutex
	states   map[string]bool
	failures map[string]error
}

func NewMemoryValveDriver() *MemoryValveDriver {
	return &MemoryValveDriver{states: map[string]bool{}, failures: map[string]error{}}
}

func (d *MemoryValveDriver) Move(valveID string, open bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.failures[valveID]; err != nil {
		return err
	}
	d.states[valveID] = open
	return nil
}

func (d *MemoryValveDriver) Fail(valveID string, err error) {
	d.mu.Lock()
	if err == nil {
		delete(d.failures, valveID)
	} else {
		d.failures[valveID] = err
	}
	d.mu.Unlock()
}

type ValveController struct {
	mu     sync.RWMutex
	driver ValveDriver
	states map[string]ValveState
	clock  func() time.Time
}

func NewValveController(trainIDs []string, driver ValveDriver, clock func() time.Time) (*ValveController, error) {
	if len(trainIDs) == 0 || driver == nil {
		return nil, errors.New("train ids and valve driver are required")
	}
	if clock == nil {
		clock = time.Now
	}
	controller := &ValveController{driver: driver, states: map[string]ValveState{}, clock: clock}
	for _, trainID := range trainIDs {
		controller.states[trainID] = ValveState{TrainID: trainID, ValveID: "product-" + trainID, UpdatedAt: clock().UTC()}
	}
	return controller, nil
}

func (c *ValveController) Set(trainID string, open bool) (ValveState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state, ok := c.states[trainID]
	if !ok {
		return ValveState{}, errors.New("product valve not found")
	}
	err := c.driver.Move(state.ValveID, open)
	state.Sequence++
	state.UpdatedAt = c.clock().UTC()
	if err != nil {
		state.Fault = err.Error()
		c.states[trainID] = state
		return state, err
	}
	state.Open = open
	state.Fault = ""
	c.states[trainID] = state
	return state, nil
}

func (c *ValveController) State(trainID string) (ValveState, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state, ok := c.states[trainID]
	return state, ok
}

func (c *ValveController) States() []ValveState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	states := make([]ValveState, 0, len(c.states))
	for _, state := range c.states {
		states = append(states, state)
	}
	return states
}
