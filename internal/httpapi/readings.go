package httpapi

import (
	"net/http"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/service"
)

func (s *Server) routeReadings(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method == http.MethodPost {
		s.handleRecordReading(w, r, runID)
		return
	}
	if r.Method == http.MethodGet {
		s.handleListReadings(w, r, runID)
		return
	}
	w.Header().Set("Allow", "GET, POST")
	writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
}
func (s *Server) handleRecordReading(w http.ResponseWriter, r *http.Request, runID string) {
	var input service.RecordReadingInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	reading, err := s.service.RecordReading(runID, input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	s.audit(runID, domain.EventReadingRecorded, "operator", "recorded reading for band "+reading.Band)
	writeJSON(w, http.StatusCreated, map[string]any{"reading": reading, "accepted": true})
}
func (s *Server) handleListReadings(w http.ResponseWriter, r *http.Request, runID string) {
	readings, err := s.service.ListReadings(runID, r.URL.Query().Get("band"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"readings": readings, "count": len(readings)})
}
