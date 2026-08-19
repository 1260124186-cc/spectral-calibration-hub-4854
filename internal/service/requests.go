package service

import "time"

type CreateRunInput struct {
	Title           string    `json:"title"`
	ReferenceSource string    `json:"reference_source"`
	Bands           []string  `json:"bands"`
	WindowStart     time.Time `json:"window_start"`
	WindowEnd       time.Time `json:"window_end"`
}
type RegisterDetectorInput struct {
	Serial   string `json:"serial"`
	Band     string `json:"band"`
	Channels int    `json:"channels"`
	Enabled  bool   `json:"enabled"`
}
type RecordReadingInput struct {
	DetectorID string    `json:"detector_id"`
	Band       string    `json:"band"`
	Value      float64   `json:"value"`
	ObservedAt time.Time `json:"observed_at"`
}
