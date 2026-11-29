package k8s

import (
	"errors"
	"testing"
	"time"
)

func metricsWith(alloc float64) Metrics {
	return Metrics{
		"node_cpu_allocatable": {{Value: alloc}},
		"pod_count":            {{Value: 3}},
	}
}

func TestTenMinEnd(t *testing.T) {
	got := TenMinEnd(time.Date(2026, 11, 30, 9, 47, 31, 0, time.FixedZone("KST", 9*3600)))
	if want := time.Date(2026, 11, 30, 0, 40, 0, 0, time.UTC); !got.Equal(want) || got.Location() != time.UTC {
		t.Errorf("TenMinEnd = %s, want %s", got, want)
	}
}

func TestMissingTenMinRowsFillsGapsNewestFirst(t *testing.T) {
	end := time.Date(2026, 11, 30, 1, 0, 0, 0, time.UTC)
	have := []string{"2026-11-30 01:00:00", "2026-11-30T00:40:00Z"}
	var asked []string
	rows, err := missingTenMinRows(end, have, func(at time.Time) (Metrics, error) {
		asked = append(asked, at.Format(timeslotLayout))
		if at.Before(end.Add(-30 * time.Minute)) {
			return metricsWith(0), nil
		}
		return metricsWith(2), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	wantAsked := []string{"2026-11-30 00:50:00", "2026-11-30 00:30:00", "2026-11-30 00:20:00"}
	if len(asked) != len(wantAsked) {
		t.Fatalf("asked %v, want %v", asked, wantAsked)
	}
	for i := range wantAsked {
		if asked[i] != wantAsked[i] {
			t.Fatalf("asked %v, want %v", asked, wantAsked)
		}
	}
	if len(rows) != 2 || rows[0].Timeslot != "2026-11-30 00:50:00" || rows[1].Timeslot != "2026-11-30 00:30:00" || rows[0].PodCount != 3 {
		t.Errorf("rows = %+v", rows)
	}
}

func TestMissingTenMinRowsFirstRunAndError(t *testing.T) {
	end := time.Date(2026, 11, 30, 1, 0, 0, 0, time.UTC)
	calls := 0
	rows, err := missingTenMinRows(end, nil, func(time.Time) (Metrics, error) {
		calls++
		return metricsWith(1), nil
	})
	if err != nil || len(rows) != TenMinSlots || calls != TenMinSlots {
		t.Fatalf("first run: rows=%d calls=%d err=%v", len(rows), calls, err)
	}
	if rows[TenMinSlots-1].Timeslot != "2026-11-28 01:10:00" {
		t.Errorf("oldest slot = %s", rows[TenMinSlots-1].Timeslot)
	}

	boom := errors.New("bob down")
	calls = 0
	rows, err = missingTenMinRows(end, nil, func(time.Time) (Metrics, error) {
		calls++
		if calls == 3 {
			return nil, boom
		}
		return metricsWith(1), nil
	})
	if !errors.Is(err, boom) || len(rows) != 2 {
		t.Errorf("error run: rows=%d err=%v", len(rows), err)
	}
}
