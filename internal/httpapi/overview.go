package httpapi

import "net/http"

func (s *Server) routeOverview(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	run, err := s.service.GetRun(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	metrics, err := s.service.Metrics(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	required, err := s.service.RequiredReadings(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	summary, err := s.service.OverviewSummary(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	capable := map[string]bool{}
	for _, band := range run.Bands {
		capable[band], _ = s.service.HasCollectionCapability(runID, band)
	}
	writeJSON(w, http.StatusOK, map[string]any{"run": run, "metrics": metrics, "required_readings": required, "policy": s.service.Policy(), "summary": summary, "collection_capability": capable})
}
