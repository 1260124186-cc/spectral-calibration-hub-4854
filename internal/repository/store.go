package repository

import (
	"sync"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

type Store struct {
	mu          sync.RWMutex
	runs        map[string]domain.CalibrationRun
	detectors   map[string]domain.Detector
	readings    map[string]domain.Reading
	assessments map[string]domain.QualityAssessment
	events      map[string]domain.AuditEvent
}

func NewStore() *Store {
	return &Store{
		runs: map[string]domain.CalibrationRun{}, detectors: map[string]domain.Detector{},
		readings: map[string]domain.Reading{}, assessments: map[string]domain.QualityAssessment{}, events: map[string]domain.AuditEvent{},
	}
}

func (s *Store) WithWrite(fn func()) { s.mu.Lock(); defer s.mu.Unlock(); fn() }
func (s *Store) WithRead(fn func())  { s.mu.RLock(); defer s.mu.RUnlock(); fn() }
