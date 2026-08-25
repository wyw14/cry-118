package api

import (
	"net/http"
	"time"
)

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	status := map[string]any{
		"status":      "ok",
		"service_id":  s.ID().String(),
		"started_at":  s.started,
		"uptime_ms":   time.Since(s.started).Milliseconds(),
		"train_count": len(s.app.Trains.Trains()),
		"journal":     "file",
	}
	writeJSON(writer, http.StatusOK, status)
}

func requestTime(request *http.Request) time.Time {
	if value := request.Header.Get("X-AquaMem-Time"); value != "" {
		if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
			return parsed.UTC()
		}
	}
	return time.Now().UTC()
}
