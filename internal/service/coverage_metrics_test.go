package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestMetricsDoesNotCompleteWhenOneBandIsMissing(t *testing.T) {
	svc := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := svc.CreateRun(CreateRunInput{
		Title:           "band completion accounting",
		ReferenceSource: "dual reference",
		Bands:           []string{"red", "blue"},
		WindowStart:     start,
		WindowEnd:       start.Add(30 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	detector, _, err := svc.RegisterDetector(run.ID, RegisterDetectorInput{
		Serial:   "RED-01",
		Band:     "red",
		Channels: 4,
		Enabled:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []float64{100, 101, 102, 103} {
		if _, err := svc.RecordReading(run.ID, RecordReadingInput{
			DetectorID: detector.ID,
			Band:       "red",
			Value:      value,
			ObservedAt: start.Add(5 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
	}
	complete, err := svc.CollectionComplete(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if complete {
		t.Fatal("collection reported complete while the blue band had no readings")
	}
}
