package service

import (
	"strings"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) RegisterDetector(runID string, input RegisterDetectorInput) (domain.Detector, domain.CalibrationRun, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return domain.Detector{}, domain.CalibrationRun{}, err
	}
	if err := validateDetectorInput(run, input); err != nil {
		return domain.Detector{}, domain.CalibrationRun{}, err
	}
	detector := domain.Detector{ID: s.ids.Next("detector"), RunID: runID, Serial: strings.ToUpper(normalizeText(input.Serial)), Band: normalizeBand(input.Band), Channels: input.Channels, Enabled: input.Enabled}
	if err := s.store.CreateDetector(detector); err != nil {
		return domain.Detector{}, domain.CalibrationRun{}, err
	}
	if detector.Enabled {
		run.MarkCollecting(s.clock.Now())
		if err := s.store.UpdateRun(run); err != nil {
			return domain.Detector{}, domain.CalibrationRun{}, err
		}
		if err := s.reopenCollection(&run); err != nil {
			return domain.Detector{}, domain.CalibrationRun{}, err
		}
	}
	return detector, run, nil
}

func (s *Service) ListDetectors(runID string) ([]domain.Detector, error) {
	if _, err := s.store.GetRun(runID); err != nil {
		return nil, err
	}
	return s.store.ListDetectors(runID), nil
}
