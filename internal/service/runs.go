package service

import (
	"strings"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) CreateRun(input CreateRunInput) (domain.CalibrationRun, error) {
	if err := validateRunInput(input); err != nil {
		return domain.CalibrationRun{}, err
	}
	now := s.clock.Now()
	bands := make([]string, 0, len(input.Bands))
	for _, band := range input.Bands {
		bands = append(bands, normalizeBand(band))
	}
	run := domain.CalibrationRun{ID: s.ids.Next("run"), Title: strings.TrimSpace(input.Title), ReferenceSource: strings.TrimSpace(input.ReferenceSource), Bands: bands, WindowStart: input.WindowStart.UTC(), WindowEnd: input.WindowEnd.UTC(), Status: domain.StatusPlanned, CreatedAt: now, UpdatedAt: now}
	if err := s.store.CreateRun(run); err != nil {
		return domain.CalibrationRun{}, err
	}
	return run, nil
}

func (s *Service) GetRun(id string) (domain.CalibrationRun, error) { return s.store.GetRun(id) }
func (s *Service) ListRuns(status *domain.RunStatus) []domain.CalibrationRun {
	return s.store.ListRuns(status)
}
