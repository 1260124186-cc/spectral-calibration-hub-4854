package repository

import (
	"sort"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Store) FindReadings(runID string, filter domain.ReadingFilter) []domain.Reading {
	filter = filter.Normalized()
	result := []domain.Reading{}
	s.WithRead(func() {
		for _, reading := range s.readings {
			if reading.RunID == runID && filter.Matches(reading) {
				result = append(result, reading)
			}
		}
	})
	sort.Slice(result, func(i, j int) bool { return result[i].ObservedAt.Before(result[j].ObservedAt) })
	return result
}

func (s *Store) DetectorReadingCount(runID, detectorID string) int {
	return len(s.FindReadings(runID, domain.ReadingFilter{DetectorID: detectorID}))
}
func (s *Store) BandReadingCount(runID, band string) int {
	return len(s.FindReadings(runID, domain.ReadingFilter{Band: band}))
}
