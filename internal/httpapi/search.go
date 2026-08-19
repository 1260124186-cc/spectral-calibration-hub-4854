package httpapi

import (
	"net/http"
	"strconv"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

func (s *Server) routeReadingSearch(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	filter, err := readingFilterFromQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	readings, err := s.service.SearchReadings(runID, filter)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	availability := map[string]any{}
	if filter.Band != "" {
		count, ready, availabilityErr := s.service.ReadingAvailability(runID, filter.Band)
		if availabilityErr != nil {
			writeDomainError(w, availabilityErr)
			return
		}
		availability = map[string]any{"count": count, "meets_minimum": ready}
	}
	writeJSON(w, http.StatusOK, map[string]any{"readings": readings, "count": len(readings), "filter": filter, "bounded": filter.IsBounded(), "availability": availability})
}

func readingFilterFromQuery(r *http.Request) (domain.ReadingFilter, error) {
	filter := domain.ReadingFilter{Band: r.URL.Query().Get("band"), DetectorID: r.URL.Query().Get("detector_id")}.Normalized()
	var err error
	if raw := r.URL.Query().Get("minimum"); raw != "" {
		filter.Minimum, err = strconv.ParseFloat(raw, 64)
		if err != nil {
			return domain.ReadingFilter{}, err
		}
	}
	if raw := r.URL.Query().Get("maximum"); raw != "" {
		filter.Maximum, err = strconv.ParseFloat(raw, 64)
		if err != nil {
			return domain.ReadingFilter{}, err
		}
	}
	return filter, nil
}
