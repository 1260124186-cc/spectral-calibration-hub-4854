package domain

import "time"

type EventAction string

const (
	EventRunCreated         EventAction = "run.created"
	EventDetectorRegistered EventAction = "detector.registered"
	EventReadingRecorded    EventAction = "reading.recorded"
	EventQualityEvaluated   EventAction = "quality.evaluated"
	EventReportViewed       EventAction = "report.viewed"
	EventRunPublished       EventAction = "run.published"
)

type AuditEvent struct {
	ID         string      `json:"id"`
	RunID      string      `json:"run_id"`
	Action     EventAction `json:"action"`
	Actor      string      `json:"actor"`
	Detail     string      `json:"detail"`
	OccurredAt time.Time   `json:"occurred_at"`
}

func (e AuditEvent) IsForRun(runID string) bool       { return e.RunID == runID }
func (e AuditEvent) IsAction(action EventAction) bool { return e.Action == action }
