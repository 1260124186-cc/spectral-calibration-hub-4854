package service

import (
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
)

func TestInvalidExportFormatDoesNotEvaluateRun(t *testing.T) {
	svc := New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := svc.CreateRun(CreateRunInput{
		Title: "export format guard", ReferenceSource: "red reference",
		Bands: []string{"red"}, WindowStart: start, WindowEnd: start.Add(30 * time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.RegisterDetector(run.ID, RegisterDetectorInput{
		Serial: "EXPORT-01", Band: "red", Channels: 4, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Export(run.ID, "csv"); err == nil {
		t.Fatal("invalid export format unexpectedly succeeded")
	}
	got, err := svc.GetRun(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.StatusCollecting {
		t.Fatalf("invalid export changed run status to %s", got.Status)
	}
}
