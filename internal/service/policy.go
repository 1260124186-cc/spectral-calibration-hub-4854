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
	// 策略更新后,旧的评估结论已不再适用,清掉所有仍可重新评估批次的缓存,
	// 使 Report/Insights 等对外出口在下次访问时按当前规则重新计算;已发布的批次保留其稳定快照。
	for _, run := range s.store.ListRuns(nil) {
		if run.Status.CanEvaluate() {
			s.store.ClearAssessment(run.ID)
		}
	}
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
