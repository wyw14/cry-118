package energy

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-118/internal/journal"
	"github.com/wyw14/cry-118/internal/model"
)

type Controller struct {
	mu     sync.Mutex
	store  *StateStore
	ledger *journal.CommandLedger
	clock  func() time.Time
}

func NewController(store *StateStore, ledger *journal.CommandLedger, clock func() time.Time) *Controller {
	if clock == nil {
		clock = time.Now
	}
	return &Controller{store: store, ledger: ledger, clock: clock}
}

func (c *Controller) Assign(deviceID, trainID string, epoch uint64) (State, error) {
	if trainID == "" || epoch == 0 {
		return State{}, errors.New("train and epoch are required")
	}
	state, ok := c.store.Get(deviceID)
	if !ok {
		return State{}, errors.New("energy recovery device not found")
	}
	state.TrainID = trainID
	state.Active = true
	state.Epoch = epoch
	state.UpdatedAt = c.clock().UTC()
	if err := c.store.Put(state); err != nil {
		return State{}, err
	}
	return state, nil
}

func (c *Controller) SetBypass(deviceID string, open bool, epoch uint64) (State, error) {
	state, ok := c.store.Get(deviceID)
	if !ok {
		return State{}, errors.New("energy recovery device not found")
	}
	if epoch != state.Epoch {
		return State{}, errors.New("bypass command epoch is stale")
	}
	state.BypassOpen = open
	state.UpdatedAt = c.clock().UTC()
	if err := c.store.Put(state); err != nil {
		return State{}, err
	}
	return state, nil
}

func (c *Controller) StableCommand(trainID string, cycleID [16]byte, deviceID, step string, epoch uint64) (model.DeviceCommand, error) {
	command := model.NewDeviceCommand(trainID, cycleID, deviceID, step, epoch, c.clock())
	if existing, ok := c.ledger.LookupStep(command.Key()); ok && existing.Accepted {
		return existing, nil
	}
	return c.ledger.Accepted(command)
}

func (c *Controller) States() []State {
	return c.store.States()
}
