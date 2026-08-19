package domain

type RunMetrics struct {
	RunID               string    `json:"run_id"`
	TargetBands         int       `json:"target_bands"`
	RegisteredDetectors int       `json:"registered_detectors"`
	EnabledDetectors    int       `json:"enabled_detectors"`
	ReadingCount        int       `json:"reading_count"`
	ReadingsPerBand     float64   `json:"readings_per_band"`
	CompletionPercent   float64   `json:"completion_percent"`
	QualityDecision     RunStatus `json:"quality_decision"`
	BlockingReasons     int       `json:"blocking_reasons"`
}

func (m RunMetrics) IsCollectionComplete() bool {
	return m.TargetBands > 0 && m.CompletionPercent >= 100
}
func (m RunMetrics) HasEnabledDetectors() bool { return m.EnabledDetectors > 0 }
