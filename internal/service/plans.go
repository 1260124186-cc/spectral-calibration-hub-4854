package service

import (
	"fmt"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Service) CollectionPlan(runID string) (domain.CollectionPlan, error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return domain.CollectionPlan{}, err
	}
	plan := domain.NewCollectionPlan(run, s.Policy())
	if err := plan.Validate(); err != nil {
		return domain.CollectionPlan{}, err
	}
	return plan, nil
}

func (s *Service) PlanProgress(runID string) (domain.PlanProgress, error) {
	plan, err := s.CollectionPlan(runID)
	if err != nil {
		return domain.PlanProgress{}, err
	}
	return plan.Progress(s.store.ListReadings(runID, "")), nil
}

func (s *Service) ObservationFitsPlan(runID string, observed time.Time) (bool, error) {
	plan, err := s.CollectionPlan(runID)
	if err != nil {
		return false, err
	}
	return plan.AcceptsObservation(observed), nil
}

func (s *Service) NextCollectionSlot(runID string) (domain.CollectionSlot, error) {
	plan, err := s.CollectionPlan(runID)
	if err != nil {
		return domain.CollectionSlot{}, err
	}
	readings := s.store.ListReadings(runID, "")
	counts := map[string]int{}
	for _, reading := range readings {
		counts[reading.Band]++
	}
	for _, slot := range plan.Slots {
		if counts[slot.Band] < slot.Ordinal {
			return slot, nil
		}
	}
	return domain.CollectionSlot{}, fmt.Errorf("all planned readings have been recorded")
}

func (s *Service) SlotWindow(runID string) (timeRange domain.ThresholdWindow, err error) {
	run, err := s.store.GetRun(runID)
	if err != nil {
		return domain.ThresholdWindow{}, err
	}
	spanMinutes := run.WindowEnd.Sub(run.WindowStart).Minutes()
	if spanMinutes <= 0 {
		return domain.ThresholdWindow{}, fmt.Errorf("run window is not positive")
	}
	return domain.NewThresholdWindow(spanMinutes, 0.10), nil
}
