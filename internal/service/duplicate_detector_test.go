package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestRegisterDetectorRejectsCaseInsensitiveDuplicateSerial(t *testing.T) {
	app := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := app.CreateRun(CreateRunInput{Title: "duplicate serial", ReferenceSource: "argon", Bands: []string{"red"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	if _, _, err := app.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "Spec-07", Band: "red", Channels: 4, Enabled: true}); err != nil {
		t.Fatalf("first detector: %v", err)
	}
	if _, _, err := app.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "spec-07", Band: "red", Channels: 4, Enabled: true}); err == nil {
		t.Fatal("case-insensitive duplicate serial was accepted")
	}
}
