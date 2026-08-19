package httpapi

import "net/http"

func (s *Server) routeExport(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	format := r.URL.Query().Get("format")
	exported, err := s.service.Export(runID, format)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"export": exported, "frozen": exported.IsFrozen(), "event_count": exported.EventCount()})
}
