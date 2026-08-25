package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/wyw14/cry-118/internal/quality"
)

type qualityRequest struct {
	Instrument string `json:"instrument"`
	TrainID    string `json:"train_id"`
	Metric     string `json:"metric"`
	Mantissa   int64  `json:"mantissa"`
	Scale      int32  `json:"scale"`
	Sequence   uint64 `json:"sequence"`
	ObservedAt string `json:"observed_at"`
}

func (s *Server) listQuality(writer http.ResponseWriter, request *http.Request) {
	items := []quality.WindowProof{}
	for _, trainID := range s.app.Config.TrainIDs {
		for _, metric := range []string{"conductivity", "rinse_conductivity"} {
			if proof, ok := s.app.Quality.Current(trainID, metric); ok {
				items = append(items, proof)
			}
		}
	}
	writeJSON(writer, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) receiveQuality(writer http.ResponseWriter, request *http.Request) {
	var payload qualityRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if payload.ObservedAt == "" {
		payload.ObservedAt = requestTime(request).Format(time.RFC3339Nano)
	}
	frame := quality.InstrumentFrame{Instrument: payload.Instrument, TrainID: payload.TrainID, Metric: payload.Metric, Mantissa: payload.Mantissa, Scale: payload.Scale, Sequence: payload.Sequence, ObservedAt: payload.ObservedAt}
	data, err := json.Marshal(frame)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	proof, err := s.app.ReceiveQuality(data)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, proof)
}
