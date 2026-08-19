package httpapi

import (
	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
	"net/http"
)

func (s *Server) routeCapabilities(w http.ResponseWriter, r *http.Request, runID string) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method is not allowed")
		return
	}
	matrix, err := s.service.CapabilityMatrix(runID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	availability := map[string]int{}
	for _, band := range matrix.Bands {
		availability[band] = matrix.AvailableForBand(band)
	}
	writeJSON(w, http.StatusOK, map[string]any{"capabilities": matrix, "available_by_band": availability, "serials": matrix.SortedSerials(), "total_channels": matrix.TotalChannels(), "disabled_by_band": disabledByBand(matrix)})
}

func disabledByBand(matrix domain.CapabilityMatrix) map[string]int {
	result := map[string]int{}
	for _, band := range matrix.Bands {
		result[band] = matrix.DisabledForBand(band)
	}
	return result
}
