package domain

import (
	"fmt"
	"sort"
	"time"
)

type CollectionPlan struct {
	RunID       string           `json:"run_id"`
	WindowStart time.Time        `json:"window_start"`
	WindowEnd   time.Time        `json:"window_end"`
	Slots       []CollectionSlot `json:"slots"`
	Policy      QualityPolicy    `json:"policy"`
}

type CollectionSlot struct {
	Band        string    `json:"band"`
	Ordinal     int       `json:"ordinal"`
	ScheduledAt time.Time `json:"scheduled_at"`
	Required    bool      `json:"required"`
}

func NewCollectionPlan(run CalibrationRun, policy QualityPolicy) CollectionPlan {
	return CollectionPlan{RunID: run.ID, WindowStart: run.WindowStart, WindowEnd: run.WindowEnd, Policy: policy, Slots: BuildCollectionSlots(run, policy)}
}

func BuildCollectionSlots(run CalibrationRun, policy QualityPolicy) []CollectionSlot {
	slots := make([]CollectionSlot, 0, policy.RequiredReadings(len(run.Bands)))
	bands := run.NormalizedBands()
	for bandIndex, band := range bands {
		for ordinal := 1; ordinal <= policy.MinimumSamples; ordinal++ {
			slots = append(slots, CollectionSlot{Band: band, Ordinal: ordinal, ScheduledAt: SlotTime(run, len(bands), policy.MinimumSamples, bandIndex, ordinal), Required: true})
		}
	}
	sort.Slice(slots, func(i, j int) bool { return slots[i].ScheduledAt.Before(slots[j].ScheduledAt) })
	return slots
}

func SlotTime(run CalibrationRun, bandCount, samplesPerBand, bandIndex, ordinal int) time.Time {
	total := bandCount * samplesPerBand
	if total <= 1 {
		return run.WindowStart
	}
	position := bandIndex*samplesPerBand + ordinal - 1
	window := run.WindowEnd.Sub(run.WindowStart)
	return run.WindowStart.Add(time.Duration(position) * window / time.Duration(total-1))
}

func (p CollectionPlan) ExpectedReadings() int { return len(p.Slots) }

func (p CollectionPlan) Bands() []string {
	unique := map[string]bool{}
	for _, slot := range p.Slots {
		unique[slot.Band] = true
	}
	bands := make([]string, 0, len(unique))
	for band := range unique {
		bands = append(bands, band)
	}
	sort.Strings(bands)
	return bands
}

func (p CollectionPlan) SlotsForBand(band string) []CollectionSlot {
	result := []CollectionSlot{}
	for _, slot := range p.Slots {
		if slot.Band == band {
			result = append(result, slot)
		}
	}
	return result
}

func (p CollectionPlan) Validate() error {
	if p.RunID == "" {
		return fmt.Errorf("collection plan requires run_id")
	}
	if !p.WindowEnd.After(p.WindowStart) {
		return fmt.Errorf("collection plan requires an ordered observation window")
	}
	if err := p.Policy.Validate(); err != nil {
		return err
	}
	if len(p.Slots) != p.Policy.RequiredReadings(len(p.Bands())) {
		return fmt.Errorf("collection plan has inconsistent slot count")
	}
	return nil
}

type PlanProgress struct {
	Expected int      `json:"expected"`
	Recorded int      `json:"recorded"`
	Missing  []string `json:"missing"`
	Percent  float64  `json:"percent"`
}

func (p CollectionPlan) Progress(readings []Reading) PlanProgress {
	counts := map[string]int{}
	for _, reading := range readings {
		counts[reading.Band]++
	}
	missing := []string{}
	for _, band := range p.Bands() {
		remaining := p.Policy.MinimumSamples - counts[band]
		for ordinal := 1; ordinal <= remaining; ordinal++ {
			missing = append(missing, fmt.Sprintf("%s sample %d", band, counts[band]+ordinal))
		}
	}
	recorded := 0
	for _, band := range p.Bands() {
		if counts[band] > p.Policy.MinimumSamples {
			recorded += p.Policy.MinimumSamples
			continue
		}
		recorded += counts[band]
	}
	percent := 0.0
	if p.ExpectedReadings() > 0 {
		percent = float64(recorded) * 100 / float64(p.ExpectedReadings())
		if percent > 100 {
			percent = 100
		}
	}
	return PlanProgress{Expected: p.ExpectedReadings(), Recorded: recorded, Missing: missing, Percent: percent}
}

func (p CollectionPlan) CompletedBands(readings []Reading) int {
	counts := map[string]int{}
	for _, reading := range readings {
		counts[reading.Band]++
	}
	completed := 0
	for _, band := range p.Bands() {
		if counts[band] >= p.Policy.MinimumSamples {
			completed++
		}
	}
	return completed
}
