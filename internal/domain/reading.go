package domain

import "time"

type Reading struct {
	ID         string    `json:"id"`
	RunID      string    `json:"run_id"`
	DetectorID string    `json:"detector_id"`
	Band       string    `json:"band"`
	Value      float64   `json:"value"`
	ObservedAt time.Time `json:"observed_at"`
	RecordedAt time.Time `json:"recorded_at"`
}

func (r Reading) SameObservation(other Reading) bool {
	return r.RunID == other.RunID && r.DetectorID == other.DetectorID && r.ObservedAt.Equal(other.ObservedAt)
}

type BandStats struct {
	Band         string  `json:"band"`
	Samples      int     `json:"samples"`
	Mean         float64 `json:"mean"`
	Min          float64 `json:"min"`
	Max          float64 `json:"max"`
	Spread       float64 `json:"spread"`
	OutlierCount int     `json:"outlier_count"`
}
