package service

import (
	"fmt"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) SearchReadings(runID string, filter domain.ReadingFilter) ([]domain.Reading, error) {
	if _, err := s.store.GetRun(runID); err != nil {
		return nil, err
	}
	if filter.Minimum > 0 && filter.Maximum > 0 && filter.Minimum > filter.Maximum {
		return nil, fmt.Errorf("minimum cannot exceed maximum")
	}
	// 规范化波段名：去除前后空白并转小写，与录入、列表路径保持一致，避免现场输入方式影响检索
	filter.Band = NormalizeBand(filter.Band)
	return s.store.FindReadings(runID, filter), nil
}

func (s *Service) ReadingAvailability(runID, band string) (int, bool, error) {
	if _, err := s.store.GetRun(runID); err != nil {
		return 0, false, err
	}
	count := s.store.BandReadingCount(runID, NormalizeBand(band))
	return count, count >= s.Policy().MinimumSamples, nil
}
