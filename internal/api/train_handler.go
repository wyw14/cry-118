package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/wyw14/cry-118/internal/train"
)

type startTrainRequest struct {
	FilterID    string  `json:"filter_id"`
	PumpID      string  `json:"pump_id"`
	Flow        float64 `json:"flow"`
	PressureBar float64 `json:"pressure_bar"`
}

func (s *Server) listTrains(writer http.ResponseWriter, request *http.Request) {
	runtimeState, err := s.app.RuntimeState()
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{
		"items":    s.app.Trains.Trains(),
		"capacity": s.app.Intake.Snapshot(),
		"manifold": s.app.Manifold.Snapshot(),
		"runtime":  runtimeState,
	})
}

func (s *Server) getTrain(writer http.ResponseWriter, request *http.Request) {
	trainID := chi.URLParam(request, "trainID")
	current, ok := s.app.Trains.Get(trainID)
	if !ok {
		writeError(writer, http.StatusNotFound, errors.New("train not found"))
		return
	}
	decision := s.app.Interlocks.Evaluate(trainID, "hp-"+trainID, "px-"+trainID)
	writeJSON(writer, http.StatusOK, map[string]any{
		"train":      current,
		"membrane":   stateOrEmpty(s.app.Membranes.State(trainID)),
		"isolations": s.app.Isolations.Active(trainID),
		"interlock":  decision,
		"isolated":   s.app.TrainIsolated(trainID),
		"permit":     stateOrEmpty(s.app.ProductPermit(trainID)),
	})
}

func (s *Server) startTrain(writer http.ResponseWriter, request *http.Request) {
	trainID := chi.URLParam(request, "trainID")
	var payload startTrainRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if payload.PumpID == "" {
		payload.PumpID = "hp-" + trainID
	}
	result, err := s.app.StartTrain(train.StartRequest{TrainID: trainID, FilterID: payload.FilterID, PumpID: payload.PumpID, Flow: payload.Flow, PressureBar: payload.PressureBar})
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, result)
}

func stateOrEmpty(value any, ok bool) any {
	if !ok {
		return nil
	}
	return value
}
