package domain

import (
	"sort"
	"strings"
	"time"
)

type CalibrationRun struct {
	ID              string     `json:"id"`
	Title           string     `json:"title"`
	ReferenceSource string     `json:"reference_source"`
	Bands           []string   `json:"bands"`
	WindowStart     time.Time  `json:"window_start"`
	WindowEnd       time.Time  `json:"window_end"`
	Status          RunStatus  `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	PublishedAt     *time.Time `json:"published_at,omitempty"`
}

func (r CalibrationRun) HasBand(band string) bool {
	for _, candidate := range r.Bands {
		if strings.EqualFold(candidate, band) {
			return true
		}
	}
	return false
}

func (r CalibrationRun) NormalizedBands() []string {
	result := make([]string, 0, len(r.Bands))
	for _, band := range r.Bands {
		result = append(result, strings.ToLower(strings.TrimSpace(band)))
	}
	sort.Strings(result)
	return result
}

func (r CalibrationRun) IsNearWindow(observed time.Time) bool {
	margin := 10 * time.Minute
	return !observed.Before(r.WindowStart.Add(-margin)) && !observed.After(r.WindowEnd.Add(margin))
}

func (r *CalibrationRun) MarkCollecting(now time.Time) {
	if r.Status == StatusPlanned {
		r.Status = StatusCollecting
		r.UpdatedAt = now
	}
}

func (r *CalibrationRun) ReopenCollection(now time.Time) {
	if r.Status == StatusBlocked || r.Status == StatusReady {
		r.Status = StatusCollecting
		r.UpdatedAt = now
	}
}

func (r *CalibrationRun) MarkEvaluation(status RunStatus, now time.Time) {
	r.Status = status
	r.UpdatedAt = now
}

func (r *CalibrationRun) MarkPublished(now time.Time) {
	r.Status = StatusPublished
	r.UpdatedAt = now
	r.PublishedAt = &now
}
