package train

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-118/internal/model"
	"github.com/wyw14/cry-118/internal/product"
)

type Coordinator struct {
	mu          sync.RWMutex
	trains      map[string]model.Train
	starter     *Starter
	transitions *Transitions
	clock       func() time.Time
}

func NewCoordinator(trainIDs []string, starter *Starter, transitions *Transitions, clock func() time.Time) (*Coordinator, error) {
	if len(trainIDs) == 0 {
		return nil, errors.New("at least one train is required")
	}
	if clock == nil {
		clock = time.Now
	}
	coordinator := &Coordinator{trains: map[string]model.Train{}, starter: starter, transitions: transitions, clock: clock}
	for _, id := range trainIDs {
		train, err := model.NewTrain(id, clock())
		if err != nil {
			return nil, err
		}
		coordinator.trains[id] = train
	}
	return coordinator, nil
}

func (c *Coordinator) Start(request StartRequest) (StartResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.trains[request.TrainID]
	if !ok {
		return StartResult{}, errors.New("train not found")
	}
	result, err := c.starter.Start(current, request)
	if result.Train.ID != "" {
		c.trains[request.TrainID] = result.Train
	}
	return result, err
}

func (c *Coordinator) Save(train model.Train) error {
	if err := train.Validate(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.trains[train.ID]; !ok {
		return errors.New("train not found")
	}
	c.trains[train.ID] = train
	return nil
}

func (c *Coordinator) Get(trainID string) (model.Train, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	train, ok := c.trains[trainID]
	return train, ok
}

func (c *Coordinator) Trains() []model.Train {
	c.mu.RLock()
	defer c.mu.RUnlock()
	trains := make([]model.Train, 0, len(c.trains))
	for _, train := range c.trains {
		trains = append(trains, train)
	}
	sort.Slice(trains, func(i, j int) bool { return trains[i].ID < trains[j].ID })
	return trains
}

func (c *Coordinator) Restore(trains []model.Train) error {
	for _, train := range trains {
		if err := c.Save(train); err != nil {
			return err
		}
	}
	return nil
}

func (c *Coordinator) Producing(trainID string, slot product.Slot, result product.SwitchResult, qualityRevision uint64) (model.Train, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.trains[trainID]
	if !ok {
		return model.Train{}, errors.New("train not found")
	}
	producing, err := c.transitions.Producing(current, slot, result, qualityRevision)
	if err != nil {
		return model.Train{}, err
	}
	c.trains[trainID] = producing
	return producing, nil
}

func (c *Coordinator) Fail(trainID, reason string) (model.Train, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	current, ok := c.trains[trainID]
	if !ok {
		return model.Train{}, errors.New("train not found")
	}
	failed, err := c.transitions.Failed(current, reason)
	if err != nil {
		return model.Train{}, err
	}
	c.trains[trainID] = failed
	return failed, nil
}
