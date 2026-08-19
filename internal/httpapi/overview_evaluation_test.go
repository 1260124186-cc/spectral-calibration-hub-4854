package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/repository"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/service"
)

func TestOverviewDoesNotEvaluateCollectingRun(t *testing.T) {
	svc := service.New(repository.NewStore())
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	run, err := svc.CreateRun(service.CreateRunInput{Title: "overview preview", ReferenceSource: "amber lamp", Bands: []string{"amber"}, WindowStart: start, WindowEnd: start.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.RegisterDetector(run.ID, service.RegisterDetectorInput{Serial: "OVERVIEW-01", Band: "amber", Channels: 2, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/runs/"+run.ID+"/overview", nil)
	response := httptest.NewRecorder()
	New(svc).Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("overview status = %d", response.Code)
	}
	got, err := svc.GetRun(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.StatusCollecting {
		t.Fatalf("overview changed run status to %s", got.Status)
	}
}
