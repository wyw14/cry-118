package quality

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type WindowConfig struct {
	MinimumSamples int           `json:"minimum_samples"`
	MaximumSpread  float64       `json:"maximum_spread"`
	MaximumAge     time.Duration `json:"maximum_age"`
	Limit          float64       `json:"limit"`
}

type WindowProof struct {
	ID         uuid.UUID       `json:"id"`
	TrainID    string          `json:"train_id"`
	Metric     string          `json:"metric"`
	Revision   uint64          `json:"revision"`
	Samples    []DecodedSample `json:"samples"`
	Average    float64         `json:"average"`
	Spread     float64         `json:"spread"`
	Qualified  bool            `json:"qualified"`
	Persisted  bool            `json:"persisted"`
	ObservedAt time.Time       `json:"observed_at"`
}

type Window struct {
	mu       sync.RWMutex
	config   WindowConfig
	revision uint64
	samples  []DecodedSample
	proof    WindowProof
}

func NewWindow(config WindowConfig) (*Window, error) {
	if config.MinimumSamples < 1 || config.MaximumSpread < 0 || config.MaximumAge <= 0 || config.Limit < 0 {
		return nil, errors.New("invalid quality window configuration")
	}
	return &Window{config: config, revision: 1}, nil
}

func (w *Window) Add(sample DecodedSample, now time.Time) WindowProof {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.samples = append(w.samples, sample)
	cutoff := now.Add(-w.config.MaximumAge)
	kept := w.samples[:0]
	for _, current := range w.samples {
		if !current.ObservedAt.Before(cutoff) {
			kept = append(kept, current)
		}
	}
	w.samples = kept
	w.proof = w.calculateLocked(false)
	return w.proof
}

func (w *Window) MarkPersisted(id uuid.UUID) (WindowProof, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.proof.ID != id || id == uuid.Nil {
		return WindowProof{}, false
	}
	w.proof.Persisted = true
	return w.proof, true
}

func (w *Window) Current() (WindowProof, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if w.proof.ID == uuid.Nil {
		return WindowProof{}, false
	}
	return cloneProof(w.proof), true
}

func (w *Window) calculateLocked(persisted bool) WindowProof {
	proof := WindowProof{ID: uuid.New(), Revision: w.revision, Samples: append([]DecodedSample(nil), w.samples...), Persisted: persisted}
	if len(w.samples) == 0 {
		return proof
	}
	proof.TrainID = w.samples[len(w.samples)-1].TrainID
	proof.Metric = w.samples[len(w.samples)-1].Metric
	proof.ObservedAt = w.samples[len(w.samples)-1].ObservedAt
	values := make([]float64, 0, len(w.samples))
	for _, sample := range w.samples {
		rounded := float64(int64(sample.Value*10)) / 10
		values = append(values, rounded)
		proof.Average += rounded
	}
	proof.Average /= float64(len(w.samples))
	sort.Float64s(values)
	proof.Spread = values[len(values)-1] - values[0]
	proof.Qualified = len(values) >= w.config.MinimumSamples && proof.Spread <= w.config.MaximumSpread && proof.Average <= w.config.Limit
	return proof
}

func cloneProof(proof WindowProof) WindowProof {
	proof.Samples = append([]DecodedSample(nil), proof.Samples...)
	return proof
}
