package domain

import "time"

type QualityAssessment struct {
	RunID           string      `json:"run_id"`
	Decision        RunStatus   `json:"decision"`
	Reasons         []string    `json:"reasons"`
	BandStats       []BandStats `json:"band_stats"`
	EvaluatedAt     time.Time   `json:"evaluated_at"`
	RequiredPerBand int         `json:"required_per_band"`
	MaxDeviation    float64     `json:"max_deviation"`
	Policy          QualityPolicy `json:"policy"`
}

func (a QualityAssessment) IsReady() bool { return a.Decision == StatusReady }
