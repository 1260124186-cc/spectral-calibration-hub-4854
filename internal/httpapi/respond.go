package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/1260124186-cc/spectral-calibration-hub/internal/domain"
)

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrRunNotFound), errors.Is(err, domain.ErrDetectorNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrDuplicateTitle), errors.Is(err, domain.ErrDuplicateDetector), errors.Is(err, domain.ErrInvalidTransition), errors.Is(err, domain.ErrDetectorDisabled), errors.Is(err, domain.ErrBandMismatch), errors.Is(err, domain.ErrPublishedRun), errors.Is(err, domain.ErrInvalidExportFormat):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusBadRequest, err.Error())
	}
}
