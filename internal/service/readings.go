package service

import (
	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) RecordReading(runID string, input RecordReadingInput) (domain.Reading, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return domain.Reading{}, err
	}
	detector, err := s.store.GetDetector(input.DetectorID)
	if err != nil {
		return domain.Reading{}, err
	}
	if err := validateReadingInput(run, detector, input); err != nil {
		return domain.Reading{}, err
	}
	now := s.clock.Now()
	reading := domain.Reading{ID: s.ids.Next("reading"), RunID: runID, DetectorID: detector.ID, Band: normalizeBand(input.Band), Value: input.Value, ObservedAt: canonicalTime(input.ObservedAt, now), RecordedAt: now}
	s.store.CreateReading(reading)
	if run.Status == domain.StatusPlanned {
		run.MarkCollecting(now)
		_ = s.store.UpdateRun(run)
	}
	if run.Status == domain.StatusReady || run.Status == domain.StatusBlocked {
		run.MarkCollecting(now)
		_ = s.store.UpdateRun(run)
	}
	s.store.ClearAssessment(runID)
	return reading, nil
}

func (s *Service) ListReadings(runID, band string) ([]domain.Reading, error) {
	if _, err := s.store.GetRun(runID); err != nil {
		return nil, err
	}
	return s.store.ListReadings(runID, normalizeBand(band)), nil
}
