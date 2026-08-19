package service

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) Insights(runID string) (domain.RunInsights, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return domain.RunInsights{}, err
	}
	assessment, ok := s.store.GetAssessment(runID)
	if !ok || assessment.Policy != s.Policy() {
		assessment, err = s.Evaluate(runID)
		if err != nil {
			return domain.RunInsights{}, err
		}
		run, _ = s.store.GetRun(runID)
	}
	policy := s.Policy()
	detectors := s.store.ListDetectors(runID)
	insights := make([]domain.BandInsight, 0, len(run.Bands))
	for _, band := range run.NormalizedBands() {
		insights = append(insights, s.buildInsight(runID, band, detectors, policy, assessment))
	}
	result := domain.RunInsights{RunID: runID, Decision: assessment.Decision, Insights: insights, Recommendations: s.recommendations(assessment, insights, policy)}
	return result, nil
}

func (s *Service) buildInsight(runID, band string, detectors []domain.Detector, policy domain.QualityPolicy, assessment domain.QualityAssessment) domain.BandInsight {
	readings := s.store.FindReadings(runID, domain.ReadingFilter{Band: band})
	values := make([]float64, 0, len(readings))
	detectorIDs := map[string]bool{}
	for _, reading := range readings {
		values = append(values, reading.Value)
		detectorIDs[reading.DetectorID] = true
	}
	insight := domain.BandInsight{Band: band, SampleCount: len(readings), DetectorCount: len(detectorIDs), Coverage: coverageLabel(len(readings), policy.MinimumSamples)}
	if len(values) == 0 {
		insight.Observations = []string{fmt.Sprintf("no readings have been recorded for %s", band)}
		return insight
	}
	insight.Mean = mean(values)
	insight.Median = median(values)
	insight.RelativeSpread = relativeSpread(values, insight.Mean)
	insight.OutlierCount = assessmentOutlierCount(assessment, band)
	insight.Observations = s.bandObservations(band, insight, detectors, policy)
	return insight
}

func (s *Service) bandObservations(band string, insight domain.BandInsight, detectors []domain.Detector, policy domain.QualityPolicy) []string {
	observations := []string{fmt.Sprintf("%s received %d of %d required readings", band, insight.SampleCount, policy.MinimumSamples)}
	if insight.DetectorCount == 0 {
		observations = append(observations, "no enabled detector contributed data")
	}
	if insight.RelativeSpread > policy.MaximumDeviation {
		observations = append(observations, fmt.Sprintf("relative spread %.3f exceeds the policy threshold %.3f", insight.RelativeSpread, policy.MaximumDeviation))
	}
	if insight.OutlierCount > 0 {
		observations = append(observations, fmt.Sprintf("%d readings are classified as outliers", insight.OutlierCount))
	}
	for _, detector := range detectors {
		if detector.SupportsBand(band) && !detector.Enabled {
			observations = append(observations, "a matching detector is currently disabled")
		}
	}
	sort.Strings(observations)
	return observations
}

func (s *Service) recommendations(assessment domain.QualityAssessment, insights []domain.BandInsight, policy domain.QualityPolicy) []string {
	if assessment.IsReady() {
		return []string{"quality gate passed; the batch can be handed off for downstream analysis"}
	}
	recommendations := []string{}
	for _, insight := range insights {
		if insight.SampleCount < policy.MinimumSamples {
			recommendations = append(recommendations, fmt.Sprintf("record %d additional %s readings", policy.MinimumSamples-insight.SampleCount, insight.Band))
		}
		if insight.OutlierCount > 0 {
			recommendations = append(recommendations, fmt.Sprintf("review detector alignment for %s before reevaluating", insight.Band))
		}
	}
	if len(recommendations) == 0 {
		recommendations = append(recommendations, "review the blocked quality decision and collect a new reference sample")
	}
	sort.Strings(recommendations)
	return recommendations
}

func mean(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}
func median(values []float64) float64 {
	copied := append([]float64(nil), values...)
	sort.Float64s(copied)
	middle := len(copied) / 2
	if len(copied)%2 == 1 {
		return copied[middle]
	}
	return (copied[middle-1] + copied[middle]) / 2
}
func relativeSpread(values []float64, avg float64) float64 {
	if len(values) < 2 || avg == 0 {
		return 0
	}
	min, max := values[0], values[0]
	for _, value := range values {
		min = math.Min(min, value)
		max = math.Max(max, value)
	}
	return (max - min) / avg
}
func coverageLabel(actual, minimum int) string {
	if actual >= minimum {
		return "complete"
	}
	if actual == 0 {
		return "missing"
	}
	return "partial"
}
func assessmentOutlierCount(assessment domain.QualityAssessment, band string) int {
	for _, stat := range assessment.BandStats {
		if strings.EqualFold(stat.Band, band) {
			return stat.OutlierCount
		}
	}
	return 0
}
