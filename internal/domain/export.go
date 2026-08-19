package domain

import "time"

type RunExport struct {
	GeneratedAt time.Time     `json:"generated_at"`
	Report      HandoffReport `json:"report"`
	Metrics     RunMetrics    `json:"metrics"`
	Events      []AuditEvent  `json:"events"`
	Format      string        `json:"format"`
}

func (e RunExport) IsFrozen() bool  { return e.Report.Run.Status == StatusPublished }
func (e RunExport) EventCount() int { return len(e.Events) }
