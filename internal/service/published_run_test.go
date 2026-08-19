package service

import (
	"errors"
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestPublishedRunRejectsNewReading(t *testing.T) {
	svc := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := svc.CreateRun(CreateRunInput{
		Title:           "published reading guard",
		ReferenceSource: "red reference",
		Bands:           []string{"red"},
		WindowStart:     start,
		WindowEnd:       start.Add(30 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	detector, _, err := svc.RegisterDetector(run.ID, RegisterDetectorInput{
		Serial:   "PUB-01",
		Band:     "red",
		Channels: 4,
		Enabled:  true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []float64{100, 101} {
		if _, err := svc.RecordReading(run.ID, RecordReadingInput{
			DetectorID: detector.ID,
			Band:       "red",
			Value:      value,
			ObservedAt: start.Add(5 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := svc.Publish(run.ID); err != nil {
		t.Fatal(err)
	}

	_, err = svc.RecordReading(run.ID, RecordReadingInput{
		DetectorID: detector.ID,
		Band:       "red",
		Value:      102,
		ObservedAt: start.Add(6 * time.Minute),
	})
	if !errors.Is(err, domain.ErrPublishedRun) {
		t.Fatalf("published run reading error = %v, want %v", err, domain.ErrPublishedRun)
	}
	got, err := svc.GetRun(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.StatusPublished {
		t.Fatalf("published run status changed to %s", got.Status)
	}
}
