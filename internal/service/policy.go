package service

import (
	"fmt"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) Policy() domain.QualityPolicy {
	min, max := s.QualityPolicy()
	return domain.QualityPolicy{MinimumSamples: min, MaximumDeviation: max}
}
func (s *Service) ConfigurePolicy(policy domain.QualityPolicy) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	s.SetQualityPolicy(policy.MinimumSamples, policy.MaximumDeviation)
	return nil
}

func (s *Service) ExplainPolicy() []string {
	policy := s.Policy()
	return []string{fmt.Sprintf("each target band requires at least %d readings", policy.MinimumSamples), fmt.Sprintf("a reading is an outlier when its relative deviation exceeds %.2f", policy.MaximumDeviation)}
}

func (s *Service) RequiredReadings(runID string) (int, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return 0, err
	}
	return s.Policy().RequiredReadings(len(run.Bands)), nil
}
