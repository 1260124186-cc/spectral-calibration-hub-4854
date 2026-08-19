package repository

import (
	"sort"
	"strings"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Store) CreateRun(run domain.CalibrationRun) error {
	var err error
	s.WithWrite(func() {
		for _, existing := range s.runs {
			if strings.EqualFold(existing.Title, run.Title) {
				err = domain.ErrDuplicateTitle
				return
			}
		}
		s.runs[run.ID] = run
	})
	return err
}

func (s *Store) GetRun(id string) (domain.CalibrationRun, error) {
	var run domain.CalibrationRun
	var ok bool
	s.WithRead(func() { run, ok = s.runs[id] })
	if !ok {
		return domain.CalibrationRun{}, domain.ErrRunNotFound
	}
	return run, nil
}

func (s *Store) UpdateRun(run domain.CalibrationRun) error {
	var exists bool
	s.WithWrite(func() {
		_, exists = s.runs[run.ID]
		if exists {
			s.runs[run.ID] = run
		}
	})
	if !exists {
		return domain.ErrRunNotFound
	}
	return nil
}

func (s *Store) ListRuns(status *domain.RunStatus) []domain.CalibrationRun {
	result := []domain.CalibrationRun{}
	s.WithRead(func() {
		for _, run := range s.runs {
			if status == nil || run.Status == *status {
				result = append(result, run)
			}
		}
	})
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.Before(result[j].CreatedAt) })
	return result
}
