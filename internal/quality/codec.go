package quality

import (
	"encoding/json"
	"errors"
	"math"
	"time"
)

type InstrumentFrame struct {
	Instrument string `json:"instrument"`
	TrainID    string `json:"train_id"`
	Metric     string `json:"metric"`
	Mantissa   int64  `json:"mantissa"`
	Scale      int32  `json:"scale"`
	Sequence   uint64 `json:"sequence"`
	ObservedAt string `json:"observed_at"`
}

type DecodedSample struct {
	Instrument string    `json:"instrument"`
	TrainID    string    `json:"train_id"`
	Metric     string    `json:"metric"`
	Value      float64   `json:"value"`
	Sequence   uint64    `json:"sequence"`
	ObservedAt time.Time `json:"observed_at"`
}

func DecodeFrame(data []byte) (DecodedSample, error) {
	var frame InstrumentFrame
	if err := json.Unmarshal(data, &frame); err != nil {
		return DecodedSample{}, err
	}
	if frame.Instrument == "" || frame.TrainID == "" || frame.Metric == "" {
		return DecodedSample{}, errors.New("instrument, train and metric are required")
	}
	if frame.Scale < -9 || frame.Scale > 9 {
		return DecodedSample{}, errors.New("instrument scale is outside supported range")
	}
	if frame.Sequence == 0 {
		return DecodedSample{}, errors.New("instrument sequence must be positive")
	}
	observed, err := time.Parse(time.RFC3339Nano, frame.ObservedAt)
	if err != nil {
		return DecodedSample{}, err
	}
	value := float64(frame.Mantissa) * math.Pow10(int(frame.Scale))
	if math.IsInf(value, 0) || math.IsNaN(value) {
		return DecodedSample{}, errors.New("decoded sample is not finite")
	}
	return DecodedSample{
		Instrument: frame.Instrument,
		TrainID:    frame.TrainID,
		Metric:     frame.Metric,
		Value:      value,
		Sequence:   frame.Sequence,
		ObservedAt: observed.UTC(),
	}, nil
}
