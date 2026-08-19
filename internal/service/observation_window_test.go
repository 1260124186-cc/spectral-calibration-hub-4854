package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestRecordReadingRejectsObservationOutsideCollectionWindow(t *testing.T) {
	svc := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := svc.CreateRun(CreateRunInput{Title: "strict collection window", ReferenceSource: "violet lamp", Bands: []string{"violet"}, WindowStart: start, WindowEnd: start.Add(30 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	detector, _, err := svc.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "WINDOW-01", Band: "violet", Channels: 2, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RecordReading(run.ID, RecordReadingInput{DetectorID: detector.ID, Band: "violet", Value: 100, ObservedAt: start.Add(50 * time.Minute)}); err == nil {
		t.Fatal("reading outside the scheduled collection window was accepted")
	}
}
