package stat

import (
	"reflect"
	"testing"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
)

func TestMonthSlots(t *testing.T) {
	t.Parallel()

	to := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	slots := monthSlots(firstMonth(to), to)
	if len(slots) != 24 || slots[0] != "2025-01" || slots[2] != "2025-03" || slots[23] != "2026-12" {
		t.Fatalf("slots=%v", slots)
	}
}

func TestMonthRulesCoverMetrics(t *testing.T) {
	t.Parallel()

	for _, name := range statmodels.StatK8sMetricNames {
		if k8sMonthRules[name] == nil {
			t.Errorf("no month rule for %s", name)
		}
	}
	for _, name := range statmodels.StatGAMetricNames {
		if gaMonthRules[name] == nil {
			t.Errorf("no month rule for %s", name)
		}
	}
	for _, name := range statmodels.StatCFMetricNames {
		if name != "sum_browserMap" && cfMonthRules[name] == nil {
			t.Errorf("no month rule for %s", name)
		}
	}
}

func TestBuildMonthlyPayload(t *testing.T) {
	t.Parallel()

	class := func(key string, requests float64) any { return map[string]any{"key": key, "requests": requests} }
	daily := app.H{
		"timeslots": []string{"2026-10-31", "2026-11-01", "2026-11-02", "2026-11-03", "2026-12-01"},
		"sum":       []any{1.0, 2.0, nil, 4.0, nil},
		"mean":      []any{1.0, 2.0, nil, 4.0, nil},
		"median":    []any{1.0, 9.0, 2.0, 4.0, nil},
		"last":      []any{1.0, 2.0, 5.0, nil, nil},
		"entries":   []any{nil, []any{class("a", 1), class("b", 2)}, []any{class("b", 3)}, nil, nil},
	}
	got := buildMonthlyPayload(daily, map[string]monthRule{
		"sum": monthSum, "mean": monthMean, "median": monthMedian, "last": monthLast, "entries": monthEntries,
	})
	want := app.H{
		"timeslots": []string{"2026-10", "2026-11", "2026-12"},
		"sum":       []any{1.0, 6.0, nil},
		"mean":      []any{1.0, 3.0, nil},
		"median":    []any{1.0, 4.0, nil},
		"last":      []any{1.0, 5.0, nil},
		"entries":   []any{nil, []any{class("a", 1), class("b", 5)}, nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

func TestBuildGSCMonthlyPayload(t *testing.T) {
	t.Parallel()

	row := func(day int, clicks, impressions, position float64) statmodels.StatNumeric {
		return statmodels.StatNumeric{Timeslot: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC), Clicks: &clicks, Impressions: &impressions, Position: &position}
	}
	got := buildGSCMonthlyPayload([]string{"2026-11", "2026-12"}, []statmodels.StatNumeric{row(1, 10, 100, 4), row(2, 20, 300, 8)})
	want := app.H{
		"timeslots":   []string{"2026-11", "2026-12"},
		"clicks":      []any{nil, 30.0},
		"impressions": []any{nil, 400.0},
		"ctr":         []any{nil, 7.5},
		"position":    []any{nil, 7.0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

func TestBuildGSCIndexPayloadByMonth(t *testing.T) {
	t.Parallel()

	day := func(month time.Month, d int) time.Time { return time.Date(2026, month, d, 0, 0, 0, 0, time.UTC) }
	got := buildGSCIndexPayload([]string{"2026-11", "2026-12"}, monthLayout,
		[]gscInspectionDay{{Day: day(12, 1), Inspected: 100, Indexed: 50}, {Day: day(12, 2), Inspected: 300, Indexed: 250}},
		[]gscSitemapDay{{Timeslot: day(12, 1), Submitted: 10}, {Timeslot: day(12, 2), Submitted: 20}},
	)
	for name, want := range map[string]any{"inspected": int64(400), "indexed_ratio": 75.0, "sitemap_submitted": int64(20)} {
		if values := got[name].([]any); values[0] != nil || values[1] != want {
			t.Errorf("%s=%v, want %v", name, values, want)
		}
	}
}
