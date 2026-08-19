package httpapi

import "github.com/1260124186-cc/spectral-calibration-hub/internal/domain"

func (s *Server) audit(runID string, action domain.EventAction, actor, detail string) {
	s.service.RecordEvent(runID, action, actor, detail)
}
