package httpapi

import (
	"net/http"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Server) handlePolicy(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"policy": s.service.Policy(), "explanation": s.service.ExplainPolicy()})
	case http.MethodPut:
		var policy domain.QualityPolicy
		if err := decodeJSON(r, &policy); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.service.ConfigurePolicy(policy); err != nil {
			writeDomainError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"policy": s.service.Policy(), "explanation": s.service.ExplainPolicy()})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
	}
}
