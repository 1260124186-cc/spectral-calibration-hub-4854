package domain

import "strings"

type ReadingFilter struct {
	Band       string  `json:"band"`
	DetectorID string  `json:"detector_id"`
	Minimum    float64 `json:"minimum"`
	Maximum    float64 `json:"maximum"`
}

func (f ReadingFilter) Matches(reading Reading) bool {
	if f.Band != "" && !strings.EqualFold(f.Band, reading.Band) {
		return false
	}
	if f.DetectorID != "" && f.DetectorID != reading.DetectorID {
		return false
	}
	if f.Minimum > 0 && reading.Value < f.Minimum {
		return false
	}
	if f.Maximum > 0 && reading.Value < f.Maximum {
		return false
	}
	return true
}

func (f ReadingFilter) WithoutMaximum() ReadingFilter {
	f.Maximum = 0
	return f
}

func (f ReadingFilter) IsBounded() bool { return f.Minimum > 0 || f.Maximum > 0 }
