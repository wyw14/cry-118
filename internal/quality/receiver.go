package quality

import (
	"errors"
	"sync"
	"time"
)

type Receiver struct {
	mu      sync.RWMutex
	windows map[string]*Window
	latest  map[string]DecodedSample
	clock   func() time.Time
}

func NewReceiver(clock func() time.Time) *Receiver {
	if clock == nil {
		clock = time.Now
	}
	return &Receiver{windows: map[string]*Window{}, latest: map[string]DecodedSample{}, clock: clock}
}

func (r *Receiver) Register(trainID, metric string, config WindowConfig) error {
	if trainID == "" || metric == "" {
		return errors.New("train and metric are required")
	}
	window, err := NewWindow(config)
	if err != nil {
		return err
	}
	r.mu.Lock()
	r.windows[key(trainID, metric)] = window
	r.mu.Unlock()
	return nil
}

func (r *Receiver) Receive(data []byte) (WindowProof, error) {
	sample, err := DecodeFrame(data)
	if err != nil {
		return WindowProof{}, err
	}
	r.mu.RLock()
	window, ok := r.windows[key(sample.TrainID, sample.Metric)]
	previous, hasPrevious := r.latest[key(sample.TrainID, sample.Metric)]
	r.mu.RUnlock()
	if !ok {
		return WindowProof{}, errors.New("quality window is not registered")
	}
	if hasPrevious && sample.Sequence <= previous.Sequence {
		return WindowProof{}, errors.New("sample sequence is not newer")
	}
	proof := window.Add(sample, r.clock())
	r.mu.Lock()
	r.latest[key(sample.TrainID, sample.Metric)] = sample
	r.mu.Unlock()
	return proof, nil
}

func (r *Receiver) Persist(trainID, metric string, proofID [16]byte) (WindowProof, bool) {
	r.mu.RLock()
	window, ok := r.windows[key(trainID, metric)]
	r.mu.RUnlock()
	if !ok {
		return WindowProof{}, false
	}
	return window.MarkPersisted(proofID)
}

func (r *Receiver) Current(trainID, metric string) (WindowProof, bool) {
	r.mu.RLock()
	window, ok := r.windows[key(trainID, metric)]
	r.mu.RUnlock()
	if !ok {
		return WindowProof{}, false
	}
	return window.Current()
}

func key(trainID, metric string) string {
	return trainID + ":" + metric
}
