package repository

import "github.com/1260124186-cc/spectral-calibration-hub/internal/domain"

func (s *Store) SaveAssessment(assessment domain.QualityAssessment) {
	s.WithWrite(func() { s.assessments[assessment.RunID] = assessment })
}

func (s *Store) GetAssessment(runID string) (domain.QualityAssessment, bool) {
	var assessment domain.QualityAssessment
	var ok bool
	s.WithRead(func() { assessment, ok = s.assessments[runID] })
	return assessment, ok
}

func (s *Store) HasAssessment(runID string) bool {
	_, ok := s.GetAssessment(runID)
	return ok
}

func (s *Store) ClearAssessment(runID string) { s.WithWrite(func() { delete(s.assessments, runID) }) }
