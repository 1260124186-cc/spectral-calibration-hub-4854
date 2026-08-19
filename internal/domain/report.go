package domain

import "fmt"

type HandoffReport struct {
	Run        CalibrationRun    `json:"run"`
	Detectors  []Detector        `json:"detectors"`
	Readings   int               `json:"reading_count"`
	Assessment QualityAssessment `json:"assessment"`
	Summary    []string          `json:"summary"`
}

func (r HandoffReport) IsPublishable() bool {
	return r.Run.Status.CanPublish() && r.Assessment.IsReady()
}

func PreviewSummary(run CalibrationRun, detectors []Detector, readingCount int) []string {
	return []string{fmt.Sprintf("run %s tracks %d target bands", run.Title, len(run.Bands)), fmt.Sprintf("%d detectors are registered", len(detectors)), fmt.Sprintf("%d readings are available for review", readingCount)}
}
