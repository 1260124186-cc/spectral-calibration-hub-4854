package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestRecordReadingRejectsDetectorFromAnotherRun(t *testing.T) {
	svc := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	first, err := svc.CreateRun(CreateRunInput{Title: "first reference", ReferenceSource: "red lamp", Bands: []string{"red"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateRun(CreateRunInput{Title: "second reference", ReferenceSource: "red lamp", Bands: []string{"red"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	detector, _, err := svc.RegisterDetector(first.ID, RegisterDetectorInput{Serial: "CROSS-01", Band: "red", Channels: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.RegisterDetector(second.ID, RegisterDetectorInput{Serial: "CROSS-02", Band: "red", Channels: 2, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecordReading(second.ID, RecordReadingInput{DetectorID: detector.ID, Band: "red", Value: 100, ObservedAt: start.Add(5 * time.Minute)}); err == nil {
		t.Fatal("reading from another run's detector was accepted")
	}
}
