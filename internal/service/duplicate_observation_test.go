package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestRecordReadingRejectsDuplicateDetectorObservation(t *testing.T) {
	svc := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := svc.CreateRun(CreateRunInput{Title: "deduplicated observation", ReferenceSource: "green lamp", Bands: []string{"green"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	detector, _, err := svc.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "DUP-01", Band: "green", Channels: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	input := RecordReadingInput{DetectorID: detector.ID, Band: "green", Value: 105, ObservedAt: start.Add(10 * time.Minute)}
	if _, err := svc.RecordReading(run.ID, input); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecordReading(run.ID, input); err == nil {
		t.Fatal("duplicate observation was accepted")
	}
}
