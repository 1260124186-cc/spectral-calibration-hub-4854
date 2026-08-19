package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestSearchReadingsTrimsAndNormalizesBand(t *testing.T) {
	svc := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := svc.CreateRun(CreateRunInput{Title: "search normalization", ReferenceSource: "red lamp", Bands: []string{"red"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	detector, _, err := svc.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "SEARCH-01", Band: "red", Channels: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecordReading(run.ID, RecordReadingInput{DetectorID: detector.ID, Band: "red", Value: 100, ObservedAt: start.Add(10 * time.Minute)}); err != nil {
		t.Fatal(err)
	}
	readings, err := svc.SearchReadings(run.ID, domain.ReadingFilter{Band: "  RED  "})
	if err != nil {
		t.Fatal(err)
	}
	if len(readings) != 1 {
		t.Fatalf("normalized band search returned %d readings, want 1", len(readings))
	}
}
