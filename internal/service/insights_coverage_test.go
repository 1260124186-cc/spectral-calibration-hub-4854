package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestInsightsMarksBandWithTooFewSamplesAsCoverageGap(t *testing.T) {
	app := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := app.CreateRun(CreateRunInput{Title: "coverage gap", ReferenceSource: "argon", Bands: []string{"blue"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	detector, _, err := app.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "BLUE-1", Band: "blue", Channels: 2, Enabled: true})
	if err != nil {
		t.Fatalf("register detector: %v", err)
	}
	if _, err := app.RecordReading(run.ID, RecordReadingInput{DetectorID: detector.ID, Band: "blue", Value: 100, ObservedAt: start.Add(5 * time.Minute)}); err != nil {
		t.Fatalf("record: %v", err)
	}
	insights, err := app.Insights(run.ID)
	if err != nil {
		t.Fatalf("insights: %v", err)
	}
	if !insights.HasCoverageGap() {
		t.Fatalf("one reading for a two-sample policy must leave a coverage gap: %+v", insights)
	}
	if insights.Insights[0].Coverage != "partial" {
		t.Fatalf("coverage = %q, want partial", insights.Insights[0].Coverage)
	}
}
