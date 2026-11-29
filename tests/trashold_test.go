package tests

import (
	"testing"
	"time"

	source "github.com/M2Kc-s4/gobench/src"
)

func TestThresholds_Check(t *testing.T) {
	sum := source.Summary{Total: 100, Failed: 5, P95: 150 * time.Millisecond}
	tests := []struct {
		name      string
		th        source.Thresholds
		wantFails int
	}{
		{"disabled", source.Thresholds{MaxP95: 0, MaxErrorRate: -1}, 0},
		{"p95 ok", source.Thresholds{MaxP95: 200 * time.Millisecond, MaxErrorRate: -1}, 0},
		{"p95 exactly at limit", source.Thresholds{MaxP95: 150 * time.Millisecond, MaxErrorRate: -1}, 0},
		{"p95 exceeded", source.Thresholds{MaxP95: 100 * time.Millisecond, MaxErrorRate: -1}, 1},
		{"errors ok", source.Thresholds{MaxErrorRate: 5}, 0},
		{"errors exceeded", source.Thresholds{MaxErrorRate: 1}, 1},
		{"both exceeded", source.Thresholds{MaxP95: 100 * time.Millisecond, MaxErrorRate: 1}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.th.Check(sum); len(got) != tt.wantFails {
				t.Errorf("Check() = %v, want %d violations", got, tt.wantFails)
			}
		})
	}
}

func TestThresholds_NoRequests(t *testing.T) {
	th := source.Thresholds{MaxP95: time.Second, MaxErrorRate: -1}
	if got := th.Check(source.Summary{}); len(got) != 1 {
		t.Errorf("zero requests must fail an enabled gate, got %v", got)
	}
	if got := (source.Thresholds{MaxErrorRate: -1}).Check(source.Summary{}); got != nil {
		t.Errorf("disabled gate must pass, got %v", got)
	}
}
