package repository

type RunCounts struct {
	Detectors int
	Enabled   int
	Readings  int
	Events    int
}

func (s *Store) CountsForRun(runID string) RunCounts {
	counts := RunCounts{}
	s.WithRead(func() {
		for _, detector := range s.detectors {
			if detector.RunID == runID {
				counts.Detectors++
				if detector.Enabled {
					counts.Enabled++
				}
			}
		}
		for _, reading := range s.readings {
			if reading.RunID == runID {
				counts.Readings++
			}
		}
		for _, event := range s.events {
			if event.RunID == runID {
				counts.Events++
			}
		}
	})
	return counts
}
