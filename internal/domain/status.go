package domain

import "fmt"

type RunStatus string

const (
	StatusPlanned    RunStatus = "planned"
	StatusCollecting RunStatus = "collecting"
	StatusReady      RunStatus = "ready"
	StatusBlocked    RunStatus = "blocked"
	StatusPublished  RunStatus = "published"
)

func (s RunStatus) String() string { return string(s) }

func (s RunStatus) CanConfigure() bool {
	return s == StatusPlanned || s == StatusCollecting || s == StatusBlocked || s == StatusReady
}

func (s RunStatus) CanCollect() bool {
	return s == StatusCollecting || s == StatusBlocked || s == StatusReady
}

func (s RunStatus) CanEvaluate() bool {
	return s == StatusCollecting || s == StatusBlocked || s == StatusReady
}

func (s RunStatus) CanPublish() bool { return s == StatusReady }
func (s RunStatus) CanInspectQuality() bool {
	return s == StatusCollecting || s == StatusBlocked || s == StatusReady || s == StatusPublished
}

func ParseStatus(value string) (RunStatus, error) {
	status := RunStatus(value)
	switch status {
	case StatusPlanned, StatusCollecting, StatusReady, StatusBlocked, StatusPublished:
		return status, nil
	default:
		return "", fmt.Errorf("unknown run status %q", value)
	}
}
