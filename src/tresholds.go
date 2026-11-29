package source

import (
	"fmt"
	"time"
)

type Thresholds struct {
	MaxP95       time.Duration
	MaxErrorRate float64
}

func (t Thresholds) Enabled() bool {
	return t.MaxP95 > 0 || t.MaxErrorRate >= 0
}

func (s Summary) ErrorRate() float64 {
	if s.Total == 0 {
		return 0
	}
	return float64(s.Failed) * 100 / float64(s.Total)
}

func (t Thresholds) Check(s Summary) []string {
	if !t.Enabled() {
		return nil
	}
	if s.Total == 0 {
		return []string{"no requests completed, nothing to check"}
	}
	var fails []string
	if t.MaxP95 > 0 && s.P95 > t.MaxP95 {
		fails = append(fails, fmt.Sprintf("p95 latency %s exceeds limit %s", ms(s.P95), ms(t.MaxP95)))
	}
	if t.MaxErrorRate >= 0 && s.ErrorRate() > t.MaxErrorRate {
		fails = append(fails, fmt.Sprintf("error rate %.2f%% exceeds limit %.2f%%", s.ErrorRate(), t.MaxErrorRate))
	}
	return fails
}
