package domain

import "sort"

type DetectorCapability struct {
	DetectorID       string `json:"detector_id"`
	Serial           string `json:"serial"`
	Band             string `json:"band"`
	Enabled          bool   `json:"enabled"`
	Channels         int    `json:"channels"`
	RecordedReadings int    `json:"recorded_readings"`
	Available        bool   `json:"available"`
}

type CapabilityMatrix struct {
	RunID        string               `json:"run_id"`
	Bands        []string             `json:"bands"`
	Capabilities []DetectorCapability `json:"capabilities"`
}

func (m CapabilityMatrix) AvailableForBand(band string) int {
	count := 0
	for _, capability := range m.Capabilities {
		if capability.Band == band && capability.Available {
			count++
		}
	}
	return count
}
func (m CapabilityMatrix) SortedSerials() []string {
	serials := make([]string, 0, len(m.Capabilities))
	for _, capability := range m.Capabilities {
		serials = append(serials, capability.Serial)
	}
	sort.Strings(serials)
	return serials
}

func (m CapabilityMatrix) DisabledForBand(band string) int {
	count := 0
	for _, capability := range m.Capabilities {
		if capability.Band == band && !capability.Enabled {
			count++
		}
	}
	return count
}

func (m CapabilityMatrix) TotalChannels() int {
	total := 0
	for _, capability := range m.Capabilities {
		total += capability.Channels
	}
	return total
}
