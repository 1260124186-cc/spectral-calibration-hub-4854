package httpapi

import (
	"net/http"
	"strconv"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"github.com/1260124186-cc/spectral-calibration-hub/internal/service"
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
	// 规范化波段名，使回显与检索结果一致，避免前后空白或大小写影响可见读数
	filter := domain.ReadingFilter{Band: service.NormalizeBand(r.URL.Query().Get("band")), DetectorID: r.URL.Query().Get("detector_id")}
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
