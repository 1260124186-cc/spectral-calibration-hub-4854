package service

import (
	"fmt"
	"strings"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) Export(runID, format string) (domain.RunExport, error) {
	report, err := s.Report(runID)
	if err != nil {
		return domain.RunExport{}, err
	}
	metrics, err := s.Metrics(runID)
	if err != nil {
		return domain.RunExport{}, err
	}
	events, err := s.ListEvents(runID)
	if err != nil {
		return domain.RunExport{}, err
	}
	format = strings.ToLower(normalizeText(format))
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "handoff" {
		return domain.RunExport{}, fmt.Errorf("format must be json or handoff")
	}
	return domain.RunExport{GeneratedAt: s.clock.Now(), Report: report, Metrics: metrics, Events: events, Format: format}, nil
}

func (s *Service) ExportSummary(runID string) (string, error) {
	exported, err := s.Export(runID, "handoff")
	if err != nil {
		return "", err
	}
	return strings.Join(exported.Report.Summary, "; "), nil
}

func (s *Service) OverviewSummary(runID string) (string, error) {
	summary, err := s.PreviewSummary(runID)
	if err != nil {
		return "", err
	}
	return strings.Join(summary, "; "), nil
}
