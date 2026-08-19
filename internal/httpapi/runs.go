package httpapi

import (
	"net/http"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/service"
)

func (s *Server) handleCreateRun(w http.ResponseWriter, r *http.Request) {
	var input service.CreateRunInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	run, err := s.service.CreateRun(input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	s.audit(run.ID, domain.EventRunCreated, "operator", "created calibration run")
	writeJSON(w, http.StatusCreated, map[string]any{"run": run, "status": run.Status})
}

func (s *Server) handleListRuns(w http.ResponseWriter, r *http.Request) {
	var status *domain.RunStatus
	if raw := r.URL.Query().Get("status"); raw != "" {
		parsed, err := domain.ParseStatus(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		status = &parsed
	}
	writeJSON(w, http.StatusOK, map[string]any{"runs": s.service.ListRuns(status), "count": len(s.service.ListRuns(status))})
}

func (s *Server) handleGetRun(w http.ResponseWriter, _ *http.Request, runID string) {
	run, err := s.service.GetRun(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"run": run})
}
