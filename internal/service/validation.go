package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func normalizeText(value string) string { return strings.TrimSpace(value) }
func normalizeBand(value string) string { return strings.ToLower(normalizeText(value)) }

func validateRunInput(input CreateRunInput) error {
	if len(normalizeText(input.Title)) < 3 {
		return fmt.Errorf("title must contain at least 3 characters")
	}
	if normalizeText(input.ReferenceSource) == "" {
		return fmt.Errorf("reference_source is required")
	}
	if input.WindowStart.IsZero() || input.WindowEnd.IsZero() || !input.WindowEnd.After(input.WindowStart) {
		return fmt.Errorf("window_end must be after window_start")
	}
	seen := map[string]bool{}
	for _, band := range input.Bands {
		normalized := normalizeBand(band)
		if normalized == "" {
			return fmt.Errorf("band cannot be empty")
		}
		if seen[normalized] {
			return fmt.Errorf("band %q is repeated", normalized)
		}
		seen[normalized] = true
	}
	if len(seen) == 0 {
		return fmt.Errorf("at least one band is required")
	}
	return nil
}

func validateDetectorInput(run domain.CalibrationRun, input RegisterDetectorInput) error {
	if !run.Status.CanConfigure() {
		return domain.ErrInvalidTransition
	}
	if normalizeText(input.Serial) == "" {
		return fmt.Errorf("serial is required")
	}
	if input.Channels <= 0 || input.Channels > 128 {
		return fmt.Errorf("channels must be between 1 and 128")
	}
	if !run.HasBand(normalizeBand(input.Band)) {
		return fmt.Errorf("detector band %q is not configured for this run", input.Band)
	}
	return nil
}

func validateReadingInput(run domain.CalibrationRun, detector domain.Detector, input RecordReadingInput) error {
	if !run.Status.CanCollect() {
		return domain.ErrInvalidTransition
	}
	if !detector.Enabled {
		return domain.ErrDetectorDisabled
	}
	if !detector.SupportsBand(input.Band) {
		return domain.ErrBandMismatch
	}
	if input.Value <= 0 || input.Value > 1000000 {
		return fmt.Errorf("reading value must be within 0 and 1000000")
	}
	if input.ObservedAt.IsZero() {
		return fmt.Errorf("observed_at is required")
	}
	if !run.IsNearWindow(input.ObservedAt) {
		return fmt.Errorf("observed_at must be within the observation window margin")
	}
	if detector.RunID != run.ID {
		return fmt.Errorf("detector does not belong to run")
	}
	return nil
}

func canonicalTime(value time.Time, fallback time.Time) time.Time {
	if value.IsZero() {
		return fallback.UTC()
	}
	return value.UTC()
}

func canonicalObservationTime(value time.Time) time.Time { return value.UTC().Round(0) }
