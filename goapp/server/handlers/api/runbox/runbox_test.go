package runbox

import (
	"testing"
	"time"
)

func TestExpired(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	ago := func(d time.Duration) *time.Time {
		at := now.Add(-d)
		return &at
	}
	tests := []struct {
		name      string
		phase     string
		updatedAt *time.Time
		want      bool
	}{
		{"old failed", "failed", ago(25 * time.Hour), true},
		{"old pending", "pending", ago(25 * time.Hour), true},
		{"recent failed", "failed", ago(23 * time.Hour), false},
		{"recent pending", "pending", ago(23 * time.Hour), false},
		{"exactly one day", "failed", ago(24 * time.Hour), false},
		{"old running", "running", ago(25 * time.Hour), false},
		{"old succeeded", "succeeded", ago(25 * time.Hour), false},
		{"no time", "failed", nil, false},
		{"zero time", "failed", &time.Time{}, true},
	}
	for _, tt := range tests {
		if got := expired(tt.phase, tt.updatedAt, now); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
