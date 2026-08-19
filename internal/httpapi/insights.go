package httpapi

import "net/http"

func (s *Server) routeInsights(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	insights, err := s.service.Insights(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"insights": insights, "coverage_gap": insights.HasCoverageGap()})
}
