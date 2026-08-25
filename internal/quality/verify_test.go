package quality_test

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/wyw14/cry-118/internal/quality"
)

func TestConductivityDecoderAppliesInstrumentScale(t *testing.T) {
	now := time.Date(2026, 8, 25, 8, 0, 0, 0, time.UTC)
	frame := quality.InstrumentFrame{Instrument: "ec-1", TrainID: "train-1", Metric: "conductivity", Mantissa: 285, Scale: -1, Sequence: 1, ObservedAt: now.Format(time.RFC3339Nano)}
	data, err := json.Marshal(frame)
	if err != nil {
		t.Fatal(err)
	}
	sample, err := quality.DecodeFrame(data)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(sample.Value-28.5) > 0.000001 {
		t.Fatalf("decoded conductivity=%v want=28.5", sample.Value)
	}
	window, err := quality.NewWindow(quality.WindowConfig{MinimumSamples: 1, MaximumSpread: 0, MaximumAge: time.Minute, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	proof := window.Add(sample, now)
	if !proof.Qualified || math.Abs(proof.Average-28.5) > 0.000001 {
		t.Fatalf("scaled sample did not qualify product water: %+v", proof)
	}
}
