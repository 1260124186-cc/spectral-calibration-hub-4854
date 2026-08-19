package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestSearchReadingsHonorsMaximumValue(t *testing.T) {
	app := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := app.CreateRun(CreateRunInput{Title: "maximum filter", ReferenceSource: "argon", Bands: []string{"red"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	detector, _, err := app.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "RED-1", Band: "red", Channels: 2, Enabled: true})
	if err != nil {
		t.Fatalf("register detector: %v", err)
	}
	for index, value := range []float64{100, 180} {
		if _, err := app.RecordReading(run.ID, RecordReadingInput{DetectorID: detector.ID, Band: "red", Value: value, ObservedAt: start.Add(time.Duration(index+1) * time.Minute)}); err != nil {
			t.Fatalf("record %.0f: %v", value, err)
		}
	}
	readings, err := app.SearchReadings(run.ID, domain.ReadingFilter{Band: "red", Maximum: 120})
	if err != nil {
		t.Fatalf("search readings: %v", err)
	}
	if len(readings) != 1 {
		t.Fatalf("maximum filter returned %d readings, want exactly 1: %+v", len(readings), readings)
	}
	if readings[0].Value != 100 {
		t.Fatalf("maximum filter returned %.0f, want 100", readings[0].Value)
	}
}
