package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestPolicyChangeReevaluatesCachedAssessment(t *testing.T) {
	svc := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := svc.CreateRun(CreateRunInput{
		Title: "policy cache refresh", ReferenceSource: "red reference",
		Bands: []string{"red"}, WindowStart: start, WindowEnd: start.Add(30 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	detector, _, err := svc.RegisterDetector(run.ID, RegisterDetectorInput{
		Serial: "POLICY-01", Band: "red", Channels: 4, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []float64{100, 101} {
		if _, err := svc.RecordReading(run.ID, RecordReadingInput{
			DetectorID: detector.ID, Band: "red", Value: value, ObservedAt: start.Add(5 * time.Minute),
		}); err != nil {
			t.Fatal(err)
		}
	}
	first, err := svc.Evaluate(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if first.Decision != domain.StatusReady {
		t.Fatalf("initial decision = %s, want ready", first.Decision)
	}
	if err := svc.ConfigurePolicy(domain.QualityPolicy{MinimumSamples: 3, MaximumDeviation: 0.15}); err != nil {
		t.Fatal(err)
	}
	report, err := svc.Report(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if report.Assessment.Decision != domain.StatusBlocked {
		t.Fatalf("decision after policy change = %s, want blocked", report.Assessment.Decision)
	}
}
