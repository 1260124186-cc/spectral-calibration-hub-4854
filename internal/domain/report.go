package domain

type HandoffReport struct {
	Run        CalibrationRun    `json:"run"`
	Detectors  []Detector        `json:"detectors"`
	Readings   int               `json:"reading_count"`
	Assessment QualityAssessment `json:"assessment"`
	Summary    []string          `json:"summary"`
}

func (r HandoffReport) IsPublishable() bool {
	return (r.Run.Status.CanPublish() || r.Run.Status == StatusPublished) && r.Assessment.IsReady()
}
