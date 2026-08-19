package service

import (
	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

type Service struct {
	store        *repository.Store
	clock        Clock
	ids          *IDGenerator
	minSamples   int
	maxDeviation float64
}

func New(store *repository.Store) *Service {
	policy := domain.DefaultQualityPolicy()
	return &Service{store: store, clock: systemClock{}, ids: &IDGenerator{}, minSamples: policy.MinimumSamples, maxDeviation: policy.MaximumDeviation}
}
func (s *Service) Store() *repository.Store      { return s.store }
func (s *Service) QualityPolicy() (int, float64) { return s.minSamples, s.maxDeviation }
func (s *Service) SetQualityPolicy(minSamples int, maxDeviation float64) {
	if minSamples > 0 {
		s.minSamples = minSamples
	}
	if maxDeviation > 0 {
		s.maxDeviation = maxDeviation
	}
}

func (s *Service) reopenCollection(run *domain.CalibrationRun) error {
	run.ReopenCollection(s.clock.Now())
	if err := s.store.UpdateRun(*run); err != nil {
		return err
	}
	s.store.ResetAssessment(run.ID)
	return nil
}
