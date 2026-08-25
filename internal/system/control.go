package system

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/energy"
	"github.com/wyw14/cry-118/internal/flush"
	"github.com/wyw14/cry-118/internal/model"
	"github.com/wyw14/cry-118/internal/pretreat"
	"github.com/wyw14/cry-118/internal/product"
	"github.com/wyw14/cry-118/internal/pump"
)

func (a *Application) BeginBackwash(filterID string) (pretreat.FilterState, error) {
	state, err := a.Pretreatment.Begin(filterID)
	if err != nil {
		return pretreat.FilterState{}, err
	}
	_, persistErr := a.recordEvidence(model.EvidencePretreatment, filterID, uuid.Nil, state.Revision, 0, false)
	return state, persistErr
}

func (a *Application) CompleteBackwash(filterID string) (pretreat.FilterState, error) {
	return a.Pretreatment.Complete(filterID)
}

func (a *Application) SubmitPretreatment(filterID string, windowRevision uint64, turbidity, limit float64) (pretreat.Proof, error) {
	proof, err := a.Pretreatment.Submit(filterID, windowRevision, turbidity, limit, true)
	if err != nil {
		return pretreat.Proof{}, err
	}
	_, persistErr := a.recordEvidence(model.EvidencePretreatment, filterID, uuid.Nil, proof.FilterRevision, proof.Turbidity, proof.Qualified)
	return proof, persistErr
}

func (a *Application) ObserveDifferential(trainID string, differential float64) (model.Isolation, bool, error) {
	state, err := a.Membranes.UpdateDifferential(trainID, differential, a.clock())
	if err != nil {
		return model.Isolation{}, false, err
	}
	decision := a.Fouling.Observe(state)
	isolation, isolate := a.Fouling.Isolation(decision, state.QualityRevision+1)
	if !isolate {
		return model.Isolation{}, false, nil
	}
	if _, err := a.Isolations.Add(isolation); err != nil {
		return model.Isolation{}, false, err
	}
	if err := a.PersistIsolations(trainID); err != nil {
		return model.Isolation{}, false, err
	}
	return isolation, true, nil
}

func (a *Application) ReleaseIsolation(trainID, owner, reason string) error {
	if _, err := a.Isolations.Release(trainID, owner, reason); err != nil {
		return err
	}
	return a.PersistIsolations(trainID)
}

func (a *Application) ReceivePumpFeedback(trainID string, actualBar float64, epoch uint64, fault string) (pump.State, error) {
	state, err := a.Pumps.Feedback("hp-"+trainID, actualBar, epoch, fault)
	if err != nil {
		return pump.State{}, err
	}
	_, persistErr := a.recordEvidence(model.EvidencePressure, trainID, uuid.Nil, epoch, actualBar, fault == "")
	return state, persistErr
}

func (a *Application) ReceiveEnergyFeedback(trainID string, efficiency float64, epoch uint64) (energy.State, error) {
	return a.EnergyListener.Apply(energy.Feedback{DeviceID: "px-" + trainID, TrainID: trainID, Efficiency: efficiency, Epoch: epoch, ObservedAt: a.clock().UTC()})
}

func (a *Application) BeginHandover(trainID, from, to string, cycleID uuid.UUID, epoch uint64) (model.DeviceCommand, energy.Handover, error) {
	if _, err := a.Energy.Assign(from, trainID, epoch); err != nil {
		return model.DeviceCommand{}, energy.Handover{}, err
	}
	handover, err := a.Handovers.Begin(trainID, cycleID, from, to, epoch)
	if err != nil {
		return model.DeviceCommand{}, energy.Handover{}, err
	}
	return a.Handovers.Execute(handover)
}

func (a *Application) RetryHandover(handover energy.Handover) (model.DeviceCommand, energy.Handover, error) {
	return a.Handovers.Retry(handover)
}

func (a *Application) ConfirmHandover(handover energy.Handover, commandID string) (energy.Handover, error) {
	if _, err := a.Commands.Confirm(commandID); err != nil {
		return energy.Handover{}, err
	}
	return a.Handovers.Continue(handover, true)
}

func (a *Application) AdvanceFlush(cycleID uuid.UUID, phase flush.Phase) (flush.Cycle, error) {
	if phase == flush.PhaseRinsing {
		for _, cycle := range a.Flushes.Cycles() {
			if cycle.ID == cycleID && cycle.Phase == flush.PhaseSoaking {
				if _, err := a.Soaks.Complete(cycle.TrainID); err != nil {
					return flush.Cycle{}, err
				}
				break
			}
		}
	}
	return a.Flushes.Advance(cycleID, phase)
}

func (a *Application) StartSoak(cycleID uuid.UUID, duration time.Duration) (flush.Cycle, model.SoakState, error) {
	cycle, state, err := a.Flushes.StartSoak(cycleID, duration)
	if err != nil {
		return flush.Cycle{}, model.SoakState{}, err
	}
	return cycle, state, a.PersistSoak(cycle.TrainID)
}

func (a *Application) FinishFlush(cycleID uuid.UUID, valveSequence uint64) (flush.Cycle, flush.CompletionEvidence, error) {
	cycle, evidence, err := a.Flushes.Finish(cycleID, true, valveSequence)
	if err != nil {
		return flush.Cycle{}, flush.CompletionEvidence{}, err
	}
	a.Fouling.Reset(cycle.TrainID)
	_, persistErr := a.recordEvidence(model.EvidenceFlush, cycle.TrainID, cycle.ID, evidence.Rinse.Quality.Revision, evidence.Rinse.VolumeLiters, true)
	return cycle, evidence, persistErr
}

func (a *Application) AbortFlush(cycleID uuid.UUID, reason string) (flush.Cycle, error) {
	return a.Flushes.Abort(cycleID, reason)
}

func (a *Application) SwitchToProduct(trainID string) (model.Train, product.SwitchResult, error) {
	current, ok := a.Trains.Get(trainID)
	if !ok {
		return model.Train{}, product.SwitchResult{}, errors.New("train not found")
	}
	permit, ok := a.ProductPermit(trainID)
	qualityRevision := current.QualityRevision
	if ok {
		qualityRevision = permit.QualityRevision
	}
	slot, ok := slotForCycle(a.Manifold.Snapshot(), current.CycleID)
	if !ok {
		return model.Train{}, product.SwitchResult{}, errors.New("train cycle has no manifold slot")
	}
	result, err := a.Switches.ToProduct(trainID)
	if err != nil {
		if failed, failErr := a.Trains.Fail(trainID, err.Error()); failErr == nil {
			_ = a.PersistTrain(failed.ID)
		}
		return model.Train{}, result, err
	}
	producing, err := a.Trains.Producing(trainID, slot, result, qualityRevision)
	if err != nil {
		return model.Train{}, result, err
	}
	return producing, result, a.PersistTrain(trainID)
}

func (a *Application) SwitchToDrain(trainID string) (product.SwitchResult, error) {
	result, switchErr := a.Switches.ToDrain(trainID)
	pumpState := a.Pumps.Snapshot("hp-" + trainID)
	_, pumpErr := a.Pumps.Stop(pumpState.DeviceID, pumpState.Epoch)
	return result, errors.Join(switchErr, pumpErr)
}

func slotForCycle(snapshot product.ManifoldSnapshot, cycleID uuid.UUID) (product.Slot, bool) {
	for _, slot := range snapshot.Slots {
		if slot.CycleID == cycleID {
			return slot, true
		}
	}
	return product.Slot{}, false
}

func (a *Application) recordEvidence(kind model.EvidenceKind, subject string, cycleID uuid.UUID, revision uint64, value float64, qualified bool) (model.Evidence, error) {
	evidence := model.NewEvidence(kind, subject, cycleID, revision, value, qualified, a.clock())
	if err := evidence.Validate(); err != nil {
		return model.Evidence{}, err
	}
	record, err := journalRecordForEvidence(evidence, a.clock())
	if err != nil {
		return model.Evidence{}, err
	}
	if _, err := a.Journal.Append(record); err != nil {
		return model.Evidence{}, err
	}
	return evidence.MarkPersisted(), nil
}
