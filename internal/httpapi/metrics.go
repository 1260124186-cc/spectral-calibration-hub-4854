package httpapi

import "net/http"

func (s *Server) routeMetrics(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	metrics, err := s.service.Metrics(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	complete, err := s.service.CollectionComplete(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"metrics": metrics, "collection_complete": complete})
}
