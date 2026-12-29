package stat

import (
	"reflect"
	"slices"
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
		if _, ok := k8sMonthRules[name]; !ok {
			t.Errorf("no month rule for k8s metric %s", name)
		}
	}
	// Every GA monthly metric must come from exactly one source (direct table, no daily rollup rule).
	for _, name := range statmodels.StatGAMetricNames {
		if !slices.Contains(gaMonthlyDirectMetrics, name) {
			t.Errorf("GA metric %s has no monthly source", name)
		}
	}
	// Every CF monthly metric (except sum_browserMap) must have exactly one source: daily rule XOR direct monthly table.
	for _, name := range statmodels.StatCFMetricNames {
		if name == "sum_browserMap" {
			continue
		}
		_, hasRule := cfMonthRules[name]
		hasDirect := slices.Contains(cfMonthlyDirectMetrics, name)
		if hasRule == hasDirect {
			t.Errorf("CF metric %s must have exactly one monthly source (rule=%v direct=%v)", name, hasRule, hasDirect)
		}
	}
}

func TestBuildMonthlyPayload(t *testing.T) {
	t.Parallel()

	class := func(key string, requests float64) any { return map[string]any{"key": key, "requests": requests} }
	// 2026-10 is complete (31 days); 2026-11 is missing days (only 2 of 30 observed) so sum/entries become nil;
	// 2026-12 is partial (in progress) so observed sum/entries are kept.
	octDays := make([]string, 31)
	octVals := make([]any, 31)
	for i := range octDays {
		octDays[i] = time.Date(2026, 10, i+1, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
		octVals[i] = 1.0
	}
	days := append(octDays, "2026-11-01", "2026-11-02", "2026-11-03", "2026-12-01")
	sumVals := append(append([]any{}, octVals...), 2.0, nil, 4.0, 7.0)
	meanVals := append(append([]any{}, octVals...), 2.0, nil, 4.0, 7.0)
	medianVals := append(append([]any{}, octVals...), 9.0, 2.0, 4.0, 7.0)
	lastVals := append(append([]any{}, octVals...), 2.0, 5.0, nil, 7.0)
	entriesVals := make([]any, len(days))
	entriesVals[31] = []any{class("a", 1), class("b", 2)}
	entriesVals[32] = []any{class("b", 3)}
	entriesVals[34] = []any{class("c", 4)}

	daily := app.H{
		"timeslots": days,
		"sum":       sumVals,
		"mean":      meanVals,
		"median":    medianVals,
		"last":      lastVals,
		"entries":   entriesVals,
	}
	partial := []bool{false, false, true}
	got := buildMonthlyPayload(daily, map[string]monthRule{
		"sum": sumMonthRule, "mean": meanMonthRule, "median": medianMonthRule, "last": lastMonthRule, "entries": entriesMonthRule,
	}, partial)
	want := app.H{
		"timeslots": []string{"2026-10", "2026-11", "2026-12"},
		"partial":   partial,
		"sum":       []any{31.0, nil, 7.0},
		"mean":      []any{1.0, 3.0, 7.0},
		"median":    []any{1.0, 4.0, 7.0},
		"last":      []any{1.0, 5.0, 7.0},
		"entries":   []any{nil, nil, []any{class("c", 4)}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

func TestMergeCFMonthlyUniquesKeepsMissingNil(t *testing.T) {
	t.Parallel()

	months := []string{"2026-10", "2026-11", "2026-12"}
	payload := app.H{"timeslots": months}
	mergeCFMonthlyUniques(payload, months, []statmodels.CFMonthly{
		{Timeslot: "2026-10-01", UniqUniques: 3527817},
		{Timeslot: "2026-12-01", UniqUniques: 0},
	})
	want := []any{float64(3527817), nil, float64(0)}
	if !reflect.DeepEqual(payload["uniq_uniques"], want) {
		t.Fatalf("got %v, want %v", payload["uniq_uniques"], want)
	}
}

func TestBuildGAMonthlyPayload(t *testing.T) {
	t.Parallel()

	months := []string{"2026-10", "2026-11", "2026-12"}
	partial := []bool{false, false, true}
	got := buildGAMonthlyPayload(months, []statmodels.GAMonthly{
		{Timeslot: "2026-10-01", ActiveUsers: 103891, Sessions: 106207, ScreenPageViews: 127043},
		{Timeslot: "2026-12-01", ActiveUsers: 0, Sessions: 0, ScreenPageViews: 0},
	}, partial)
	if !reflect.DeepEqual(got["active_users"], []any{float64(103891), nil, float64(0)}) {
		t.Fatalf("active_users=%v", got["active_users"])
	}
	if !reflect.DeepEqual(got["partial"], partial) {
		t.Fatalf("partial=%v", got["partial"])
	}
}

func TestBuildGSCMonthlyPayload(t *testing.T) {
	t.Parallel()

	row := func(day int, clicks, impressions, position float64) statmodels.StatNumeric {
		return statmodels.StatNumeric{Timeslot: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC), Clicks: &clicks, Impressions: &impressions, Position: &position}
	}
	partial := []bool{false, true}
	got := buildGSCMonthlyPayload([]string{"2026-11", "2026-12"}, []statmodels.StatNumeric{row(1, 10, 100, 4), row(2, 20, 300, 8)}, partial)
	want := app.H{
		"timeslots":   []string{"2026-11", "2026-12"},
		"partial":     partial,
		"clicks":      []any{nil, 30.0},
		"impressions": []any{nil, 400.0},
		"ctr":         []any{nil, 7.5},
		"position":    []any{nil, 7.0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

func TestHourlyPartialAndTrimFirstSlot(t *testing.T) {
	t.Parallel()

	// At 14:05Z, hourlyEndUTC(..., 10) yields 13:00Z, which has already ended (partial=false).
	slots := []string{"2026-12-30T12:00:00Z", "2026-12-30T13:00:00Z"}
	p1 := hourlyPartial(slots, time.Date(2026, 12, 30, 14, 5, 0, 0, time.UTC))
	if !reflect.DeepEqual(p1, []bool{false, false}) {
		t.Fatalf("14:05 partial=%v, want [false false]", p1)
	}
	// At 14:15Z, the newest slot is 14:00Z, which is still in progress (partial=true).
	slots2 := []string{"2026-12-30T13:00:00Z", "2026-12-30T14:00:00Z"}
	p2 := hourlyPartial(slots2, time.Date(2026, 12, 30, 14, 15, 0, 0, time.UTC))
	if !reflect.DeepEqual(p2, []bool{false, true}) {
		t.Fatalf("14:15 partial=%v, want [false true]", p2)
	}

	ext := app.H{
		"timeslots": []string{"2026-10", "2026-11", "2026-12"},
		"partial":   []bool{false, false, true},
		"pages":     []any{100.0, 110.0, 120.0},
	}
	trimmed, prev := trimFirstSlot(ext, []string{"pages"})
	if !reflect.DeepEqual(trimmed["timeslots"], []string{"2026-11", "2026-12"}) ||
		!reflect.DeepEqual(trimmed["partial"], []bool{false, true}) ||
		!reflect.DeepEqual(trimmed["pages"], []any{110.0, 120.0}) ||
		prev["pages"] != 100.0 {
		t.Fatalf("trimmed=%v prev=%v", trimmed, prev)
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
