package domain

type BandInsight struct {
	Band           string   `json:"band"`
	SampleCount    int      `json:"sample_count"`
	DetectorCount  int      `json:"detector_count"`
	Mean           float64  `json:"mean"`
	Median         float64  `json:"median"`
	RelativeSpread float64  `json:"relative_spread"`
	OutlierCount   int      `json:"outlier_count"`
	Coverage       string   `json:"coverage"`
	Observations   []string `json:"observations"`
}

type RunInsights struct {
	RunID           string        `json:"run_id"`
	Decision        RunStatus     `json:"decision"`
	Insights        []BandInsight `json:"insights"`
	Recommendations []string      `json:"recommendations"`
}

func (r RunInsights) HasCoverageGap() bool {
	for _, insight := range r.Insights {
		if insight.Coverage != "complete" {
			return true
		}
	}
	return false
}
