package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/flush"
)

type beginFlushRequest struct {
	TrainID string `json:"train_id"`
}

type rinseRequest struct {
	TrainID       string    `json:"train_id"`
	VolumeLiters  float64   `json:"volume_liters"`
	ValveSequence uint64    `json:"valve_sequence"`
	Samples       []float64 `json:"samples"`
}

type advanceFlushRequest struct {
	Phase flush.Phase `json:"phase"`
}

type soakRequest struct {
	DurationSeconds int64 `json:"duration_seconds"`
}

type finishFlushRequest struct {
	ValveSequence uint64 `json:"valve_sequence"`
}

type abortFlushRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) listFlushes(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"items": s.app.Flushes.Cycles()})
}

func (s *Server) beginFlush(writer http.ResponseWriter, request *http.Request) {
	var payload beginFlushRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	cycle, err := s.app.BeginFlush(payload.TrainID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, cycle)
}

func (s *Server) submitRinse(writer http.ResponseWriter, request *http.Request) {
	cycleID, err := uuid.Parse(chi.URLParam(request, "cycleID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, errors.New("invalid flush cycle id"))
		return
	}
	var payload rinseRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	proof, err := s.app.SubmitRinse(payload.TrainID, cycleID, payload.VolumeLiters, payload.ValveSequence, payload.Samples)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, proof)
}

func (s *Server) advanceFlush(writer http.ResponseWriter, request *http.Request) {
	cycleID, err := parseCycleID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var payload advanceFlushRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	cycle, err := s.app.AdvanceFlush(cycleID, payload.Phase)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, cycle)
}

func (s *Server) startSoak(writer http.ResponseWriter, request *http.Request) {
	cycleID, err := parseCycleID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var payload soakRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	cycle, state, err := s.app.StartSoak(cycleID, time.Duration(payload.DurationSeconds)*time.Second)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"cycle": cycle, "soak": state})
}

func (s *Server) finishFlush(writer http.ResponseWriter, request *http.Request) {
	cycleID, err := parseCycleID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var payload finishFlushRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	cycle, evidence, err := s.app.FinishFlush(cycleID, payload.ValveSequence)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"cycle": cycle, "evidence": evidence})
}

func (s *Server) abortFlush(writer http.ResponseWriter, request *http.Request) {
	cycleID, err := parseCycleID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var payload abortFlushRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	cycle, err := s.app.AbortFlush(cycleID, payload.Reason)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, cycle)
}

func parseCycleID(request *http.Request) (uuid.UUID, error) {
	cycleID, err := uuid.Parse(chi.URLParam(request, "cycleID"))
	if err != nil {
		return uuid.Nil, errors.New("invalid flush cycle id")
	}
	return cycleID, nil
}
