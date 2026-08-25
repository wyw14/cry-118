package system

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/flush"
	"github.com/wyw14/cry-118/internal/model"
	"github.com/wyw14/cry-118/internal/quality"
	"github.com/wyw14/cry-118/internal/train"
)

func (a *Application) StartTrain(request train.StartRequest) (train.StartResult, error) {
	decision := a.Interlocks.Evaluate(request.TrainID, request.PumpID, "px-"+request.TrainID)
	if !decision.Allowed && len(decision.Reasons) > 0 {
		return train.StartResult{}, errors.New(decision.Reasons[0])
	}
	result, err := a.Trains.Start(request)
	if result.Train.ID != "" {
		persistErr := a.PersistTrain(result.Train.ID)
		err = errors.Join(err, persistErr)
	}
	return result, err
}

func (a *Application) ReceiveQuality(data []byte) (quality.WindowProof, error) {
	proof, err := a.Quality.Receive(data)
	if err != nil {
		return quality.WindowProof{}, err
	}
	if proof.Qualified {
		persisted, ok := a.Quality.Persist(proof.TrainID, proof.Metric, proof.ID)
		if ok {
			proof = persisted
		}
	}
	if proof.Metric == "conductivity" {
		if err := a.Membranes.UpdateQuality(proof.TrainID, proof.Average, proof.Revision, a.clock()); err != nil {
			return quality.WindowProof{}, err
		}
		a.Permits.SyncQualityRevision(proof.TrainID, proof.Revision)
	}
	return proof, nil
}

func (a *Application) BeginFlush(trainID string) (flush.Cycle, error) {
	cycle, err := a.Flushes.Begin(trainID)
	if err != nil {
		return flush.Cycle{}, err
	}
	current, ok := a.Trains.Get(trainID)
	if ok && current.Phase == model.PhaseProducing {
		next, transitionErr := current.Transition(model.PhaseFlushing, a.clock())
		if transitionErr != nil {
			return flush.Cycle{}, transitionErr
		}
		if err := a.Trains.Save(next); err != nil {
			return flush.Cycle{}, err
		}
		if err := a.PersistTrain(trainID); err != nil {
			return flush.Cycle{}, err
		}
	}
	return cycle, nil
}

func (a *Application) SubmitRinse(trainID string, cycleID uuid.UUID, volume float64, valveSequence uint64, samples []float64) (quality.RinseProof, error) {
	var window quality.WindowProof
	for index, value := range samples {
		frame := quality.InstrumentFrame{Instrument: "rinse-" + trainID, TrainID: trainID, Metric: "rinse_conductivity", Mantissa: int64(value * 10), Scale: -1, Sequence: uint64(index + 1), ObservedAt: a.clock().Add(time.Duration(index) * time.Second).UTC().Format(time.RFC3339Nano)}
		data, err := json.Marshal(frame)
		if err != nil {
			return quality.RinseProof{}, err
		}
		var receiveErr error
		window, receiveErr = a.ReceiveQuality(data)
		if receiveErr != nil {
			return quality.RinseProof{}, receiveErr
		}
	}
	proof := quality.RinseProof{TrainID: trainID, CycleID: cycleID, VolumeLiters: volume, Quality: window, ValveSequence: valveSequence}
	if err := a.Rinses.Put(proof); err != nil {
		return quality.RinseProof{}, err
	}
	return proof, nil
}
