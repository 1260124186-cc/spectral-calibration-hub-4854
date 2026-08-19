package service

import (
	"fmt"
	"math"
	"sort"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) Evaluate(runID string) (domain.QualityAssessment, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return domain.QualityAssessment{}, err
	}
	if !run.Status.CanEvaluate() {
		return domain.QualityAssessment{}, domain.ErrInvalidTransition
	}
	stats, reasons := s.calculateBandStats(run, s.store.ListReadings(runID, ""))
	decision := domain.StatusReady
	if len(reasons) > 0 {
		decision = domain.StatusBlocked
	}
	assessment := domain.QualityAssessment{RunID: runID, Decision: decision, Reasons: reasons, BandStats: stats, EvaluatedAt: s.clock.Now(), RequiredPerBand: s.minSamples, MaxDeviation: s.maxDeviation}
	run.MarkEvaluation(decision, assessment.EvaluatedAt)
	if err := s.store.UpdateRun(run); err != nil {
		return domain.QualityAssessment{}, err
	}
	s.store.SaveAssessment(assessment)
	return assessment, nil
}

func (s *Service) StoredAssessment(runID string) (domain.QualityAssessment, bool) {
	return s.store.GetAssessment(runID)
}

func (s *Service) calculateBandStats(run domain.CalibrationRun, readings []domain.Reading) ([]domain.BandStats, []string) {
	byBand := map[string][]float64{}
	for _, reading := range readings {
		byBand[reading.Band] = append(byBand[reading.Band], reading.Value)
	}
	stats := make([]domain.BandStats, 0, len(run.Bands))
	reasons := []string{}
	for _, band := range run.NormalizedBands() {
		values := byBand[band]
		stat := buildBandStats(band, values, s.maxDeviation)
		stats = append(stats, stat)
		if len(values) < s.minSamples {
			reasons = append(reasons, fmt.Sprintf("band %s has %d samples; at least %d are required", band, len(values), s.minSamples))
			continue
		}
		if stat.OutlierCount > 0 {
			reasons = append(reasons, fmt.Sprintf("band %s contains %d outlier readings", band, stat.OutlierCount))
		}
	}
	sort.Strings(reasons)
	return stats, reasons
}

func buildBandStats(band string, values []float64, maxDeviation float64) domain.BandStats {
	stat := domain.BandStats{Band: band, Samples: len(values)}
	if len(values) == 0 {
		return stat
	}
	min, max, sum := values[0], values[0], 0.0
	for _, value := range values {
		sum += value
		if value < min {
			min = value
		}
		if value > max {
			max = value
		}
	}
	stat.Mean = sum / float64(len(values))
	stat.Min = min
	stat.Max = max
	stat.Spread = max - min
	if stat.Mean == 0 {
		return stat
	}
	for _, value := range values {
		if math.Abs(value-stat.Mean)/stat.Mean > maxDeviation {
			stat.OutlierCount++
		}
	}
	return stat
}
