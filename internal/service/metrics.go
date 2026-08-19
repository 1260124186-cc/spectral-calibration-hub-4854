package service

import "github.com/1260124186-cc/spectral-calibration-hub/internal/domain"

func (s *Service) Metrics(runID string) (domain.RunMetrics, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return domain.RunMetrics{}, err
	}
	counts := s.store.CountsForRun(runID)
	assessment, ok := s.store.GetAssessment(runID)
	metrics := domain.RunMetrics{RunID: runID, TargetBands: len(run.Bands), RegisteredDetectors: counts.Detectors, EnabledDetectors: s.store.EnabledDetectorCount(runID), ReadingCount: counts.Readings, QualityDecision: run.Status}
	if len(run.Bands) > 0 {
		metrics.ReadingsPerBand = float64(counts.Readings) / float64(len(run.Bands))
		policy := s.Policy()
		required := policy.RequiredReadings(len(run.Bands))
		if required > 0 {
			metrics.CompletionPercent = float64(counts.Readings) * 100 / float64(required)
			if metrics.CompletionPercent > 100 {
				metrics.CompletionPercent = 100
			}
		}
	}
	if ok {
		metrics.QualityDecision = assessment.Decision
		metrics.BlockingReasons = len(assessment.Reasons)
	}
	return metrics, nil
}

func (s *Service) CollectionComplete(runID string) (bool, error) {
	metrics, err := s.Metrics(runID)
	if err != nil {
		return false, err
	}
	return metrics.IsCollectionComplete() && metrics.HasEnabledDetectors(), nil
}
