package system

import (
	"github.com/wyw14/cry-118/internal/journal"
	"github.com/wyw14/cry-118/internal/train"
)

func (a *Application) restore() error {
	snapshot, err := a.Snapshots.Load()
	if err != nil {
		return err
	}
	replayed, err := journal.Replay(a.Journal, snapshot)
	if err != nil {
		return err
	}
	recovery := train.NewRecovery(a.Trains, a.clock)
	if err := recovery.Restore(replayed); err != nil {
		return err
	}
	for _, trainID := range a.Config.TrainIDs {
		if _, err := recovery.Reconcile(trainID); err != nil {
			return err
		}
	}
	for _, isolations := range replayed.Isolations {
		if err := a.Isolations.Restore(isolations); err != nil {
			return err
		}
	}
	for _, soak := range replayed.Soaks {
		if err := a.Soaks.Restore(soak); err != nil {
			return err
		}
	}
	return nil
}

func (a *Application) PersistTrain(trainID string) error {
	current, ok := a.Trains.Get(trainID)
	if !ok {
		return nil
	}
	record, err := journal.NewRecord("train-"+trainID, "train.updated", trainID, current.CycleID, current, a.clock())
	if err != nil {
		return err
	}
	_, err = a.Journal.Append(record)
	return err
}

func (a *Application) PersistIsolations(trainID string) error {
	values := a.Isolations.Active(trainID)
	record, err := journal.NewRecord("train-"+trainID, "isolation.updated", trainID, [16]byte{}, values, a.clock())
	if err != nil {
		return err
	}
	_, err = a.Journal.Append(record)
	return err
}

func (a *Application) PersistSoak(trainID string) error {
	state, ok := a.Soaks.State(trainID)
	if !ok {
		return nil
	}
	record, err := journal.NewRecord("train-"+trainID, "soak.updated", trainID, [16]byte{}, state, a.clock())
	if err != nil {
		return err
	}
	_, err = a.Journal.Append(record)
	return err
}
