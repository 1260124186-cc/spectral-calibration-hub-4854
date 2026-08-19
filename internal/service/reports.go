package service

import (
	"fmt"
	"sort"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) Report(runID string) (domain.HandoffReport, error) {
	snapshot, err := s.store.SnapshotRun(runID)
	if err != nil {
		return domain.HandoffReport{}, err
	}
	assessment := snapshot.Assessment
	if !snapshot.HasAssessment {
		assessment, err = s.Evaluate(runID)
		if err != nil {
			return domain.HandoffReport{}, err
		}
		snapshot.Run, _ = s.store.GetRun(runID)
	}
	report := domain.HandoffReport{Run: snapshot.Run, Detectors: snapshot.Detectors, Readings: len(snapshot.Readings), Assessment: assessment, Summary: buildSummary(snapshot.Run, snapshot.Detectors, len(snapshot.Readings), assessment)}
	return report, nil
}

func (s *Service) PreviewSummary(runID string) ([]string, error) {
	snapshot, err := s.store.PreviewSnapshot(runID)
	if err != nil {
		return nil, err
	}
	return domain.PreviewSummary(snapshot.Run, snapshot.Detectors, len(snapshot.Readings)), nil
}

func (s *Service) Publish(runID string) (domain.HandoffReport, error) {
	report, err := s.Report(runID)
	if err != nil {
		return domain.HandoffReport{}, err
	}
	if !report.IsPublishable() {
		return domain.HandoffReport{}, domain.ErrInvalidTransition
	}
	run := report.Run
	run.MarkPublished(s.clock.Now())
	if err := s.store.UpdateRun(run); err != nil {
		return domain.HandoffReport{}, err
	}
	report.Run = run
	report.Summary = append(report.Summary, "batch is published and immutable")
	return report, nil
}

func buildSummary(run domain.CalibrationRun, detectors []domain.Detector, readingCount int, assessment domain.QualityAssessment) []string {
	enabled := 0
	for _, detector := range detectors {
		if detector.Enabled {
			enabled++
		}
	}
	summary := []string{fmt.Sprintf("run %s tracks %d target bands", run.Title, len(run.Bands)), fmt.Sprintf("%d of %d detectors are enabled", enabled, len(detectors)), fmt.Sprintf("%d readings are included in the handoff snapshot", readingCount), fmt.Sprintf("quality decision is %s", assessment.Decision.String())}
	if len(assessment.Reasons) > 0 {
		summary = append(summary, assessment.Reasons...)
	}
	sort.Strings(summary)
	return summary
}
