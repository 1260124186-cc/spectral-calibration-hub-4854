package httpapi

import (
	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"net/http"
)

func (s *Server) routeReport(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	report, err := s.service.Report(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	s.audit(runID, domain.EventReportViewed, "coordinator", "viewed handoff report")
	writeJSON(w, http.StatusOK, map[string]any{"report": report, "decision": report.Assessment.Decision})
}
func (s *Server) routePublish(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	report, err := s.service.Publish(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	s.audit(runID, domain.EventRunPublished, "coordinator", "published handoff report")
	writeJSON(w, http.StatusOK, map[string]any{"report": report, "status": report.Run.Status})
}
