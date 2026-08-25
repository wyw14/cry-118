package api

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/energy"
)

type pretreatmentRequest struct {
	WindowRevision uint64  `json:"window_revision"`
	Turbidity      float64 `json:"turbidity"`
	Limit          float64 `json:"limit"`
}

type differentialRequest struct {
	DifferentialBar float64 `json:"differential_bar"`
}

type isolationReleaseRequest struct {
	Owner  string `json:"owner"`
	Reason string `json:"reason"`
}

type pumpFeedbackRequest struct {
	ActualBar float64 `json:"actual_bar"`
	Epoch     uint64  `json:"epoch"`
	Fault     string  `json:"fault"`
}

type energyFeedbackRequest struct {
	Efficiency float64 `json:"efficiency"`
	Epoch      uint64  `json:"epoch"`
}

type handoverRequest struct {
	CycleID   uuid.UUID       `json:"cycle_id"`
	From      string          `json:"from"`
	To        string          `json:"to"`
	Epoch     uint64          `json:"epoch"`
	CommandID string          `json:"command_id"`
	Handover  energy.Handover `json:"handover"`
}

func (s *Server) beginBackwash(writer http.ResponseWriter, request *http.Request) {
	state, err := s.app.BeginBackwash(chi.URLParam(request, "filterID"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, state)
}

func (s *Server) completeBackwash(writer http.ResponseWriter, request *http.Request) {
	state, err := s.app.CompleteBackwash(chi.URLParam(request, "filterID"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, state)
}

func (s *Server) submitPretreatment(writer http.ResponseWriter, request *http.Request) {
	var payload pretreatmentRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	proof, err := s.app.SubmitPretreatment(chi.URLParam(request, "filterID"), payload.WindowRevision, payload.Turbidity, payload.Limit)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, proof)
}

func (s *Server) observeDifferential(writer http.ResponseWriter, request *http.Request) {
	var payload differentialRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	isolation, isolated, err := s.app.ObserveDifferential(chi.URLParam(request, "trainID"), payload.DifferentialBar)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"isolated": isolated, "isolation": isolation})
}

func (s *Server) releaseIsolation(writer http.ResponseWriter, request *http.Request) {
	var payload isolationReleaseRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if err := s.app.ReleaseIsolation(chi.URLParam(request, "trainID"), payload.Owner, payload.Reason); err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"released": true})
}

func (s *Server) pumpFeedback(writer http.ResponseWriter, request *http.Request) {
	var payload pumpFeedbackRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, err := s.app.ReceivePumpFeedback(chi.URLParam(request, "trainID"), payload.ActualBar, payload.Epoch, payload.Fault)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, state)
}

func (s *Server) energyFeedback(writer http.ResponseWriter, request *http.Request) {
	var payload energyFeedbackRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, err := s.app.ReceiveEnergyFeedback(chi.URLParam(request, "trainID"), payload.Efficiency, payload.Epoch)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, state)
}

func (s *Server) beginHandover(writer http.ResponseWriter, request *http.Request) {
	var payload handoverRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	command, handover, err := s.app.BeginHandover(chi.URLParam(request, "trainID"), payload.From, payload.To, payload.CycleID, payload.Epoch)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"command": command, "handover": handover})
}

func (s *Server) retryHandover(writer http.ResponseWriter, request *http.Request) {
	var payload handoverRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	command, handover, err := s.app.RetryHandover(payload.Handover)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"command": command, "handover": handover})
}

func (s *Server) confirmHandover(writer http.ResponseWriter, request *http.Request) {
	var payload handoverRequest
	if err := decodeJSON(request, &payload); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if payload.CommandID == "" {
		writeError(writer, http.StatusBadRequest, errors.New("command id is required"))
		return
	}
	handover, err := s.app.ConfirmHandover(payload.Handover, payload.CommandID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, handover)
}

func (s *Server) switchProduct(writer http.ResponseWriter, request *http.Request) {
	current, result, err := s.app.SwitchToProduct(chi.URLParam(request, "trainID"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"train": current, "switch": result})
}

func (s *Server) switchDrain(writer http.ResponseWriter, request *http.Request) {
	result, err := s.app.SwitchToDrain(chi.URLParam(request, "trainID"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, result)
}
