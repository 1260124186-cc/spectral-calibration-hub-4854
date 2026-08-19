package repository

import (
	"sort"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Store) AddEvent(event domain.AuditEvent) {
	s.WithWrite(func() {
		if s.events == nil {
			s.events = map[string]domain.AuditEvent{}
		}
		s.events[event.ID] = event
	})
}

func (s *Store) ListEvents(runID string) []domain.AuditEvent {
	result := []domain.AuditEvent{}
	s.WithRead(func() {
		for _, event := range s.events {
			if event.IsForRun(runID) {
				result = append(result, event)
			}
		}
	})
	sort.Slice(result, func(i, j int) bool {
		if result[i].OccurredAt.Equal(result[j].OccurredAt) {
			return result[i].ID > result[j].ID
		}
		return result[i].OccurredAt.Before(result[j].OccurredAt)
	})
	return result
}

func (s *Store) CountEvents(runID string, action domain.EventAction) int {
	count := 0
	s.WithRead(func() {
		for _, event := range s.events {
			if event.IsForRun(runID) && event.IsAction(action) {
				count++
			}
		}
	})
	return count
}
