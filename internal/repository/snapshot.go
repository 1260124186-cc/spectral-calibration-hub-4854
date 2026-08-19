package repository

import "github.com/1260124186-cc/spectral-calibration-hub/internal/domain"

type Snapshot struct {
	Run           domain.CalibrationRun
	Detectors     []domain.Detector
	Readings      []domain.Reading
	Assessment    domain.QualityAssessment
	HasAssessment bool
}

func (s *Store) PreviewSnapshot(runID string) (Snapshot, error) {
	run, err := s.GetRun(runID)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{Run: run, Detectors: s.ListDetectors(runID), Readings: s.ListReadings(runID, "")}, nil
}

func (s *Store) SnapshotRun(runID string) (Snapshot, error) {
	run, err := s.GetRun(runID)
	if err != nil {
		return Snapshot{}, err
	}
	assessment, ok := s.GetAssessment(runID)
	return Snapshot{Run: run, Detectors: s.ListDetectors(runID), Readings: s.ListReadings(runID, ""), Assessment: assessment, HasAssessment: ok}, nil
}
