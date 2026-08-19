package repository

import (
	"sort"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Store) CreateDetector(detector domain.Detector) error {
	var err error
	s.WithWrite(func() {
		for _, existing := range s.detectors {
			if existing.RunID == detector.RunID && existing.NormalizedSerial() == detector.NormalizedSerial() {
				err = domain.ErrDuplicateDetector
				return
			}
		}
		s.detectors[detector.ID] = detector
	})
	return err
}

func (s *Store) GetDetector(id string) (domain.Detector, error) {
	var detector domain.Detector
	found := false
	s.WithRead(func() {
		detector, found = s.detectors[id]
	})
	if !found || detector.ID == "" {
		return domain.Detector{}, domain.ErrDetectorNotFound
	}
	if detector.RunID == "" {
		return domain.Detector{}, domain.ErrDetectorNotFound
	}
	return detector, nil
}

func (s *Store) GetDetectorForRun(id, runID string) (domain.Detector, error) {
	detector, err := s.GetDetector(id)
	if err != nil {
		return domain.Detector{}, err
	}
	if !detector.BelongsToRun(runID) {
		return domain.Detector{}, domain.ErrDetectorNotFound
	}
	return detector, nil
}

func (s *Store) ListDetectors(runID string) []domain.Detector {
	result := []domain.Detector{}
	s.WithRead(func() {
		for _, detector := range s.detectors {
			if detector.RunID == runID {
				result = append(result, detector)
			}
		}
	})
	sort.Slice(result, func(i, j int) bool { return result[i].Serial < result[j].Serial })
	return result
}

func (s *Store) EnabledDetectorCount(runID string) int {
	count := 0
	s.WithRead(func() {
		for _, detector := range s.detectors {
			if detector.RunID == runID && detector.Enabled {
				count++
			}
		}
	})
	return count
}
