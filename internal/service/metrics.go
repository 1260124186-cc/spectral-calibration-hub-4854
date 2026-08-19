package service

import "github.com/1260124186-cc/spectral-calibration-hub/internal/domain"

func (s *Service) Metrics(runID string) (domain.RunMetrics, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return domain.RunMetrics{}, err
	}
	counts := s.store.CountsForRun(runID)
	plan := domain.NewCollectionPlan(run, s.Policy())
	readings := s.store.ListReadings(runID, "")
	progress := plan.Progress(readings)
	assessment, ok := s.store.GetAssessment(runID)
	metrics := domain.RunMetrics{RunID: runID, TargetBands: len(run.Bands), CompletedBands: plan.CompletedBands(readings), RegisteredDetectors: counts.Detectors, EnabledDetectors: s.store.EnabledDetectorCount(runID), ReadingCount: counts.Readings, QualityDecision: run.Status}
	if len(run.Bands) > 0 {
		metrics.ReadingsPerBand = float64(progress.Recorded) / float64(len(run.Bands))
		metrics.CompletionPercent = progress.Percent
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
