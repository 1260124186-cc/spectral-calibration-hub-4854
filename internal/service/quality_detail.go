package service

import (
	"fmt"
	"sort"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

type QualityDetail struct {
	RunID    string                                  `json:"run_id"`
	Decision domain.RunStatus                        `json:"decision"`
	Windows  map[string]domain.ThresholdWindow       `json:"windows"`
	Checks   map[string][]domain.ThresholdEvaluation `json:"checks"`
}

func (s *Service) QualityDetails(runID string) (QualityDetail, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return QualityDetail{}, err
	}
	if !run.Status.CanInspectQuality() {
		return QualityDetail{}, domain.ErrInvalidTransition
	}
	assessment, ok := s.StoredAssessment(runID)
	if !ok {
		assessment, err = s.Evaluate(runID)
		if err != nil {
			return QualityDetail{}, err
		}
	}
	detail := QualityDetail{RunID: runID, Decision: assessment.Decision, Windows: map[string]domain.ThresholdWindow{}, Checks: map[string][]domain.ThresholdEvaluation{}}
	for _, stats := range assessment.BandStats {
		if stats.Samples == 0 {
			continue
		}
		window := domain.NewThresholdWindow(stats.Mean, s.Policy().MaximumDeviation)
		detail.Windows[stats.Band] = window
		readings := s.store.ListReadings(runID, stats.Band)
		values := make([]float64, 0, len(readings))
		for _, reading := range readings {
			values = append(values, reading.Value)
		}
		detail.Checks[stats.Band] = domain.EvaluateValues(window, values)
	}
	return detail, nil
}

func (s *Service) QualityNarrative(runID string) ([]string, error) {
	detail, err := s.QualityDetails(runID)
	if err != nil {
		return nil, err
	}
	lines := []string{fmt.Sprintf("quality decision: %s", detail.Decision)}
	bands := make([]string, 0, len(detail.Checks))
	for band := range detail.Checks {
		bands = append(bands, band)
	}
	sort.Strings(bands)
	for _, band := range bands {
		failed := 0
		for _, check := range detail.Checks[band] {
			if !check.Pass {
				failed++
			}
		}
		lines = append(lines, fmt.Sprintf("%s has %d threshold failures", band, failed))
	}
	return lines, nil
}
