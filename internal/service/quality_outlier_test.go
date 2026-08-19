package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestEvaluateBlocksRunWhenBandContainsOutlier(t *testing.T) {
	app := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := app.CreateRun(CreateRunInput{Title: "outlier review", ReferenceSource: "argon", Bands: []string{"red"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	detector, _, err := app.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "RD-1", Band: "red", Channels: 4, Enabled: true})
	if err != nil {
		t.Fatalf("register detector: %v", err)
	}
	for _, value := range []float64{100, 102, 180} {
		if _, err := app.RecordReading(run.ID, RecordReadingInput{DetectorID: detector.ID, Band: "red", Value: value, ObservedAt: start.Add(10 * time.Minute)}); err != nil {
			t.Fatalf("record reading: %v", err)
		}
	}
	assessment, err := app.Evaluate(run.ID)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if assessment.Decision != domain.StatusBlocked {
		t.Fatalf("decision = %s, want blocked; reasons=%v", assessment.Decision, assessment.Reasons)
	}
	if len(assessment.Reasons) == 0 {
		t.Fatal("expected an outlier reason")
	}
}
