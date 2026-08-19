package repository

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func TestListEventsOrdersEqualTimestampsByID(t *testing.T) {
	store := NewStore()
	at := time.Date(2026, 8, 19, 9, 0, 0, 0, time.UTC)
	store.AddEvent(domain.AuditEvent{ID: "event-0001", RunID: "run-1", Action: domain.EventRunCreated, OccurredAt: at})
	store.AddEvent(domain.AuditEvent{ID: "event-0002", RunID: "run-1", Action: domain.EventDetectorRegistered, OccurredAt: at})
	events := store.ListEvents("run-1")
	if len(events) != 2 || events[0].ID != "event-0001" || events[1].ID != "event-0002" {
		t.Fatalf("equal-time events ordered as %v, want event-0001 then event-0002", []string{events[0].ID, events[1].ID})
	}
}
