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
	filter = filter.WithoutMaximum()
	return s.store.FindReadings(runID, filter), nil
}

func (s *Service) ReadingAvailability(runID, band string) (int, bool, error) {
	if _, err := s.store.GetRun(runID); err != nil {
		return 0, false, err
	}
	count := s.store.BandReadingCount(runID, band)
	return count, count >= s.Policy().MinimumSamples, nil
}
