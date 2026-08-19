package service

import (
	"sort"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) CapabilityMatrix(runID string) (domain.CapabilityMatrix, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return domain.CapabilityMatrix{}, err
	}
	detectors := s.store.ListDetectors(runID)
	capabilities := make([]domain.DetectorCapability, 0, len(detectors))
	for _, detector := range detectors {
		readings := s.store.DetectorReadingCount(runID, detector.ID)
		capabilities = append(capabilities, domain.DetectorCapability{DetectorID: detector.ID, Serial: detector.Serial, Band: detector.Band, Enabled: detector.Enabled, Channels: detector.Channels, RecordedReadings: readings, Available: detector.Enabled && run.Status != domain.StatusPublished})
	}
	sort.Slice(capabilities, func(i, j int) bool { return capabilities[i].Serial < capabilities[j].Serial })
	return domain.CapabilityMatrix{RunID: runID, Bands: run.NormalizedBands(), Capabilities: capabilities}, nil
}

func (s *Service) HasCollectionCapability(runID string, band string) (bool, error) {
	matrix, err := s.CapabilityMatrix(runID)
	if err != nil {
		return false, err
	}
	return matrix.AvailableForBand(normalizeBand(band)) > 0, nil
}
