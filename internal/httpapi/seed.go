package httpapi

import (
	"time"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/service"
)

func SeedDemo(svc *service.Service) error {
	start := time.Date(2026, 8, 19, 8, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	run, err := svc.CreateRun(service.CreateRunInput{Title: "demo calibration run", ReferenceSource: "argon-lamp", Bands: []string{"blue", "red"}, WindowStart: start, WindowEnd: end})
	if err != nil {
		return err
	}
	for _, item := range []struct{ serial, band string }{{"DEMO-BLUE", "blue"}, {"DEMO-RED", "red"}} {
		detector, _, err := svc.RegisterDetector(run.ID, service.RegisterDetectorInput{Serial: item.serial, Band: item.band, Channels: 4, Enabled: true})
		if err != nil {
			return err
		}
		for _, value := range []float64{100, 102} {
			if _, err := svc.RecordReading(run.ID, service.RecordReadingInput{DetectorID: detector.ID, Band: item.band, Value: value, ObservedAt: start.Add(10 * time.Minute)}); err != nil {
				return err
			}
		}
	}
	_, err = svc.Evaluate(run.ID)
	return err
}
