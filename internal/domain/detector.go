package domain

import "strings"

type Detector struct {
	ID       string `json:"id"`
	RunID    string `json:"run_id"`
	Serial   string `json:"serial"`
	Band     string `json:"band"`
	Channels int    `json:"channels"`
	Enabled  bool   `json:"enabled"`
}

func (d Detector) NormalizedSerial() string { return strings.ToUpper(strings.TrimSpace(d.Serial)) }
func (d Detector) NormalizedBand() string   { return strings.ToLower(strings.TrimSpace(d.Band)) }
func (d Detector) SupportsBand(band string) bool {
	return d.NormalizedBand() == strings.ToLower(strings.TrimSpace(band))
}

func (d Detector) BelongsToRun(runID string) bool {
	return d.RunID != "" && d.RunID == runID
}
