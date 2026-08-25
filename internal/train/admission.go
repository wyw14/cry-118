package train

import (
	"errors"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/intake"
)

type Admission struct {
	intake *intake.Service
}

func NewAdmission(service *intake.Service) *Admission {
	return &Admission{intake: service}
}

func (a *Admission) Reserve(trainID string, cycleID uuid.UUID, flow float64) (intake.Reservation, error) {
	if a.intake == nil {
		return intake.Reservation{}, errors.New("intake service is unavailable")
	}
	snapshot := a.intake.Snapshot()
	if flow > snapshot.Available {
		return intake.Reservation{}, errors.New("requested flow exceeds available intake capacity")
	}
	return a.intake.Admit(trainID, cycleID, flow)
}

func (a *Admission) Release(cycleID uuid.UUID) bool {
	return a.intake != nil && a.intake.Release(cycleID)
}
