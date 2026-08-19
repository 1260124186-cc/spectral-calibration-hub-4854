package service

import (
	"fmt"
	"strings"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) Export(runID, format string) (domain.RunExport, error) {
	// 导出参数不合法时直接拒绝，不触发评估、不改写状态、不留副作用
	format = strings.ToLower(normalizeText(format))
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "handoff" {
		return domain.RunExport{}, fmt.Errorf("format must be json or handoff")
	}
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
	return domain.RunExport{GeneratedAt: s.clock.Now(), Report: report, Metrics: metrics, Events: events, Format: format}, nil
}

func (s *Service) ExportSummary(runID string) (string, error) {
	exported, err := s.Export(runID, "handoff")
	if err != nil {
		return "", err
	}
	return strings.Join(exported.Report.Summary, "; "), nil
}
