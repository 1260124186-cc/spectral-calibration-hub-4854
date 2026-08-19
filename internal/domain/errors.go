package domain

import "errors"

var (
	ErrRunNotFound       = errors.New("calibration run was not found")
	ErrDetectorNotFound  = errors.New("detector was not found")
	ErrDuplicateTitle    = errors.New("a calibration run with this title already exists")
	ErrDuplicateDetector = errors.New("detector serial is already registered for this run")
	ErrInvalidTransition = errors.New("run state does not allow this operation")
	ErrDetectorDisabled  = errors.New("disabled detector cannot submit readings")
	ErrBandMismatch      = errors.New("reading band does not match detector configuration")
	ErrDetectorNotInRun  = errors.New("detector does not belong to this run")
	ErrPublishedRun      = errors.New("published run is immutable")
)
