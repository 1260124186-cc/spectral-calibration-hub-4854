package httpapi

import (
	"net/http"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/service"
)

func (s *Server) routeDetectors(w http.ResponseWriter, r *http.Request, runID string) {
	switch r.Method {
	case http.MethodPost:
		s.handleRegisterDetector(w, r, runID)
	case http.MethodGet:
		s.handleListDetectors(w, r, runID)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
	}
}
func (s *Server) handleRegisterDetector(w http.ResponseWriter, r *http.Request, runID string) {
	var input service.RegisterDetectorInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	detector, run, err := s.service.RegisterDetector(runID, input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	s.audit(runID, domain.EventDetectorRegistered, "operator", "registered detector "+detector.Serial)
	writeJSON(w, http.StatusCreated, map[string]any{"detector": detector, "status": run.Status, "serial_key": detector.Serial})
}
func (s *Server) handleListDetectors(w http.ResponseWriter, _ *http.Request, runID string) {
	detectors, err := s.service.ListDetectors(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"detectors": detectors, "count": len(detectors)})
}
