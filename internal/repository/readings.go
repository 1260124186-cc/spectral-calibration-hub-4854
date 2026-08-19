package repository

import (
	"sort"
	"strings"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Store) CreateReading(reading domain.Reading) error {
	var err error
	s.WithWrite(func() {
		for _, existing := range s.readings {
			if existing.SameObservation(reading) {
				err = domain.ErrDuplicateReading
				return
			}
		}
		s.readings[reading.ID] = reading
	})
	return err
}

func (s *Store) ListReadings(runID string, band string) []domain.Reading {
	result := []domain.Reading{}
	s.WithRead(func() {
		for _, reading := range s.readings {
			if reading.RunID == runID && (band == "" || strings.EqualFold(band, reading.Band)) {
				result = append(result, reading)
			}
		}
	})
	sort.Slice(result, func(i, j int) bool { return result[i].ObservedAt.Before(result[j].ObservedAt) })
	return result
}

func (s *Store) ReadingCount(runID string) int { return len(s.ListReadings(runID, "")) }
