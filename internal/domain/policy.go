package domain

import "fmt"

type QualityPolicy struct {
	MinimumSamples   int     `json:"minimum_samples"`
	MaximumDeviation float64 `json:"maximum_deviation"`
}

func DefaultQualityPolicy() QualityPolicy {
	return QualityPolicy{MinimumSamples: 2, MaximumDeviation: 0.15}
}
func (p QualityPolicy) Validate() error {
	if p.MinimumSamples < 1 || p.MinimumSamples > 100 {
		return fmt.Errorf("minimum_samples must be between 1 and 100")
	}
	if p.MaximumDeviation <= 0 || p.MaximumDeviation > 1 {
		return fmt.Errorf("maximum_deviation must be greater than 0 and at most 1")
	}
	return nil
}
func (p QualityPolicy) RequiredReadings(bands int) int {
	if bands < 1 {
		return 0
	}
	return bands * p.MinimumSamples
}
