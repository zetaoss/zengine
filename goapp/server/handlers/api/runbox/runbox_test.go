package runbox

import (
	"testing"
	"time"
)

func TestExpired(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name      string
		phase     string
		updatedAt time.Time
		want      bool
	}{
		{"old failed", "failed", now.Add(-25 * time.Hour), true},
		{"old pending", "pending", now.Add(-25 * time.Hour), true},
		{"recent failed", "failed", now.Add(-23 * time.Hour), false},
		{"recent pending", "pending", now.Add(-23 * time.Hour), false},
		{"exactly one day", "failed", now.Add(-24 * time.Hour), false},
		{"old running", "running", now.Add(-25 * time.Hour), false},
		{"old succeeded", "succeeded", now.Add(-25 * time.Hour), false},
		{"no time", "failed", time.Time{}, false},
	}
	for _, tt := range tests {
		if got := expired(tt.phase, tt.updatedAt, now); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
