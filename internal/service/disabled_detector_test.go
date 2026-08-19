package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestRecordReadingRejectsDisabledDetector(t *testing.T) {
	app := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := app.CreateRun(CreateRunInput{Title: "disabled detector", ReferenceSource: "argon", Bands: []string{"blue"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	detector, _, err := app.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "DISABLED-1", Band: "blue", Channels: 2, Enabled: false})
	if err != nil {
		t.Fatalf("register detector: %v", err)
	}
	if _, err := app.RecordReading(run.ID, RecordReadingInput{DetectorID: detector.ID, Band: "blue", Value: 100, ObservedAt: start.Add(5 * time.Minute)}); err == nil {
		t.Fatal("disabled detector reading was accepted")
	}
}
