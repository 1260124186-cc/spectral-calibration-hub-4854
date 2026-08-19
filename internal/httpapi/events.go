package httpapi

import (
	"net/http"
	"sort"
)

func (s *Server) routeEvents(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	events, err := s.service.ListEvents(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	sort.SliceStable(events, func(i, j int) bool { return events[i].Before(events[j]) })
	writeJSON(w, http.StatusOK, map[string]any{"events": events, "count": len(events)})
}
