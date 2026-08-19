package service

import (
	"fmt"
	"sort"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) RecordEvent(runID string, action domain.EventAction, actor, detail string) domain.AuditEvent {
	event := domain.AuditEvent{ID: s.ids.Next("event"), RunID: runID, Action: action, Actor: normalizeText(actor), Detail: normalizeText(detail), OccurredAt: s.clock.Now()}
	if event.Actor == "" {
		event.Actor = "system"
	}
	if event.Detail == "" {
		event.Detail = fmt.Sprintf("%s was recorded", action)
	}
	s.store.AddEvent(event)
	return event
}

func (s *Service) ListEvents(runID string) ([]domain.AuditEvent, error) {
	if _, err := s.store.GetRun(runID); err != nil {
		return nil, err
	}
	events := s.store.ListEvents(runID)
	sort.SliceStable(events, func(i, j int) bool { return events[i].Before(events[j]) })
	return events, nil
}
func (s *Service) EventCount(runID string, action domain.EventAction) int {
	return s.store.CountEvents(runID, action)
}
