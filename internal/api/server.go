package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/wyw14/cry-118/internal/system"
)

type Server struct {
	app     *system.Application
	router  chi.Router
	started time.Time
	id      uuid.UUID
}

func NewServer(app *system.Application, now time.Time) (*Server, error) {
	if app == nil {
		return nil, errors.New("application is required")
	}
	server := &Server{app: app, router: chi.NewRouter(), started: now.UTC(), id: uuid.New()}
	server.routes()
	return server, nil
}

func (s *Server) routes() {
	s.router.Get("/healthz", s.health)
	s.router.Route("/api", func(router chi.Router) {
		router.Get("/trains", s.listTrains)
		router.Post("/trains/{trainID}/start", s.startTrain)
		router.Get("/trains/{trainID}", s.getTrain)
		router.Post("/trains/{trainID}/differential", s.observeDifferential)
		router.Post("/trains/{trainID}/isolation/release", s.releaseIsolation)
		router.Post("/trains/{trainID}/pump/feedback", s.pumpFeedback)
		router.Post("/trains/{trainID}/energy/feedback", s.energyFeedback)
		router.Post("/trains/{trainID}/energy/handover", s.beginHandover)
		router.Post("/trains/{trainID}/energy/handover/retry", s.retryHandover)
		router.Post("/trains/{trainID}/energy/handover/confirm", s.confirmHandover)
		router.Post("/trains/{trainID}/product", s.switchProduct)
		router.Post("/trains/{trainID}/drain", s.switchDrain)
		router.Post("/filters/{filterID}/backwash/begin", s.beginBackwash)
		router.Post("/filters/{filterID}/backwash/complete", s.completeBackwash)
		router.Post("/filters/{filterID}/proof", s.submitPretreatment)
		router.Get("/quality", s.listQuality)
		router.Post("/quality", s.receiveQuality)
		router.Get("/flushes", s.listFlushes)
		router.Post("/flushes", s.beginFlush)
		router.Post("/flushes/{cycleID}/rinse", s.submitRinse)
		router.Post("/flushes/{cycleID}/advance", s.advanceFlush)
		router.Post("/flushes/{cycleID}/soak", s.startSoak)
		router.Post("/flushes/{cycleID}/finish", s.finishFlush)
		router.Post("/flushes/{cycleID}/abort", s.abortFlush)
	})
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) ID() uuid.UUID {
	return s.id
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, err error) {
	writeJSON(writer, status, map[string]any{"error": err.Error(), "status": status})
}

func decodeJSON(request *http.Request, value any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, request.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return err
	}
	return nil
}
