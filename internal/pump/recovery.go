package pump

import "errors"

type Recovery struct {
	store *StateStore
}

func NewRecovery(store *StateStore) *Recovery {
	return &Recovery{store: store}
}

func (r *Recovery) Restore(states []State) error {
	for _, state := range states {
		if state.Running && state.TrainID == "" {
			return errors.New("running pump has no train assignment")
		}
		if err := r.store.Put(state); err != nil {
			return err
		}
	}
	return nil
}

func (r *Recovery) SafeState(deviceID string) (State, error) {
	state, ok := r.store.Get(deviceID)
	if !ok {
		return State{}, errors.New("pump not found")
	}
	if state.Fault != "" {
		state.Running = false
		state.TargetBar = 0
		state.ActualBar = 0
		if err := r.store.Put(state); err != nil {
			return State{}, err
		}
	}
	return state, nil
}

func (r *Recovery) States() []State {
	return r.store.States()
}
