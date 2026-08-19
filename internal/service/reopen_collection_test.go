package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestRegisteringEnabledDetectorReopensBlockedCollection(t *testing.T) {
	svc := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := svc.CreateRun(CreateRunInput{Title: "reopen collection", ReferenceSource: "cyan lamp", Bands: []string{"cyan"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "REOPEN-01", Band: "cyan", Channels: 2, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if assessment, err := svc.Evaluate(run.ID); err != nil || assessment.Decision != domain.StatusBlocked {
		t.Fatalf("initial assessment = %#v, %v", assessment, err)
	}
	if _, _, err := svc.RegisterDetector(run.ID, RegisterDetectorInput{Serial: "REOPEN-02", Band: "cyan", Channels: 2, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.GetRun(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.StatusCollecting {
		t.Fatalf("status after new detector = %s", got.Status)
	}
}
