package httpapi

import (
	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"net/http"
)

func (s *Server) routeEvaluation(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	assessment, err := s.service.Evaluate(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	s.audit(runID, domain.EventQualityEvaluated, "reviewer", "evaluated calibration quality")
	writeJSON(w, http.StatusOK, map[string]any{"assessment": assessment, "decision": assessment.Decision})
}
