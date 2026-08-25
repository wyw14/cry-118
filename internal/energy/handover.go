package energy

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/model"
)

type Handover struct {
	ID          uuid.UUID `json:"id"`
	TrainID     string    `json:"train_id"`
	CycleID     uuid.UUID `json:"cycle_id"`
	FromDevice  string    `json:"from_device"`
	ToDevice    string    `json:"to_device"`
	Epoch       uint64    `json:"epoch"`
	Step        string    `json:"step"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
}

type HandoverCoordinator struct {
	controller *Controller
	clock      func() time.Time
}

func NewHandoverCoordinator(controller *Controller, clock func() time.Time) *HandoverCoordinator {
	if clock == nil {
		clock = time.Now
	}
	return &HandoverCoordinator{controller: controller, clock: clock}
}

func (c *HandoverCoordinator) Begin(trainID string, cycleID uuid.UUID, from, to string, epoch uint64) (Handover, error) {
	if trainID == "" || cycleID == uuid.Nil || from == "" || to == "" || from == to || epoch == 0 {
		return Handover{}, errors.New("complete handover identity is required")
	}
	return Handover{ID: uuid.New(), TrainID: trainID, CycleID: cycleID, FromDevice: from, ToDevice: to, Epoch: epoch, Step: "open-bypass", StartedAt: c.clock().UTC()}, nil
}

func (c *HandoverCoordinator) Execute(handover Handover) (model.DeviceCommand, Handover, error) {
	command, err := c.controller.StableCommand(handover.TrainID, handover.CycleID, handover.FromDevice, handover.Step, handover.Epoch)
	if err != nil {
		return model.DeviceCommand{}, handover, err
	}
	if _, err := c.controller.SetBypass(handover.FromDevice, true, handover.Epoch); err != nil {
		return model.DeviceCommand{}, handover, err
	}
	handover.Step = "await-bypass-confirmation"
	return command, handover, nil
}

func (c *HandoverCoordinator) Continue(handover Handover, confirmed bool) (Handover, error) {
	if handover.Step != "await-bypass-confirmation" {
		return Handover{}, errors.New("handover is not waiting for bypass confirmation")
	}
	if !confirmed {
		handover.Step = "open-bypass"
		return handover, nil
	}
	if _, err := c.controller.Assign(handover.ToDevice, handover.TrainID, handover.Epoch); err != nil {
		return Handover{}, err
	}
	handover.Step = "complete"
	handover.CompletedAt = c.clock().UTC()
	return handover, nil
}

func (c *HandoverCoordinator) Retry(handover Handover) (model.DeviceCommand, Handover, error) {
	// A retry must reuse the stable handover identity established by Begin so
	// that completed steps are recognised as the same attempt. Generating a new
	// id here would make the retry look like a brand-new handover, so the
	// open-bypass step would be re-accepted and re-executed even though the field
	// device (e.g. PX-3's bypass) had already moved — a late position
	// confirmation would then drop feed pressure a second time.
	if handover.ID == uuid.Nil {
		return model.DeviceCommand{}, handover, errors.New("handover identity is required for retry")
	}
	// Re-arm the open-bypass step only when we are mid-flight waiting on the
	// bypass confirmation. A retry from any other step keeps the step so that
	// genuinely un-executed steps still proceed from where they left off.
	if handover.Step == "await-bypass-confirmation" {
		handover.Step = "open-bypass"
	}
	return c.Execute(handover)
}
