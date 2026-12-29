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
	for _, name := range statmodels.StatGAMetricNames {
		if !slices.Contains(gaMonthlyDirectMetrics, name) {
			t.Errorf("GA metric %s has no monthly source", name)
		}
	}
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
		"timeslots":     []string{"2026-10", "2026-11", "2026-12"},
		"partial":       partial,
		"sum":           []any{31.0, 6.0, 7.0},
		"mean":          []any{1.0, 3.0, 7.0},
		"median":        []any{1.0, 4.0, 7.0},
		"last":          []any{1.0, 5.0, 7.0},
		"observed_days": map[string][]int{"sum": {0, 2, 0}, "entries": {0, 2, 0}},
		"entries":       []any{nil, []any{class("a", 1), class("b", 5)}, []any{class("c", 4)}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
}

func TestMergeCFMonthlyUniquesKeepsMissingNil(t *testing.T) {
	t.Parallel()

	months := []string{"2026-10", "2026-11", "2026-12"}
	payload := app.H{"timeslots": months, "partial": []bool{false, false, true}}
	mergeCFMonthly(payload, months, []statmodels.CFMonthly{
		{Timeslot: "2026-10-01", ThroughDate: "2026-10-31", FetchedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), UniqUniques: 3527817},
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
		{Timeslot: "2026-10-01", ThroughDate: "2026-10-31", FetchedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), ActiveUsers: 103891, Sessions: 106207, ScreenPageViews: 127043},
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

	slots := []string{"2026-12-30T12:00:00Z", "2026-12-30T13:00:00Z"}
	p1 := hourlyPartial(slots, time.Date(2026, 12, 30, 14, 5, 0, 0, time.UTC))
	if !reflect.DeepEqual(p1, []bool{false, false}) {
		t.Fatalf("14:05 partial=%v, want [false false]", p1)
	}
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

func TestMonthlySourcePrecedence(t *testing.T) {
	t.Parallel()
	months := []string{"2026-01", "2026-02"}
	days := map[string][]int{"sum_requests": {29, 0}}
	payload := app.H{"timeslots": months, "partial": []bool{false, false}, "observed_days": days, "sum_requests": []any{1.0, 2.0}}
	n := uint64(24255136)
	row := statmodels.CFMonthly{Timeslot: "2026-01-01", ThroughDate: "2026-01-31", FetchedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), SumRequests: &n, SumBytes: &n, SumPageViews: &n, SumCachedBytes: &n, SumCachedRequests: &n}
	early := row
	early.Timeslot = "2026-02-01"
	early.ThroughDate = "2026-02-28"
	early.FetchedAt = time.Date(2026, 2, 28, 23, 59, 59, 0, time.UTC)
	mergeCFMonthly(payload, months, []statmodels.CFMonthly{row, early})
	if !reflect.DeepEqual(payload["sum_requests"], []any{float64(n), 2.0}) || days["sum_requests"][0] != 0 || payload["uniq_uniques"].([]any)[1] != nil {
		t.Fatal(payload)
	}
}

func TestRateCoverage(t *testing.T) {
	t.Parallel()
	daily := app.H{"a": []any{1.0, 2.0, nil}, "b": []any{0.0, nil, 3.0}}
	keepDaysWithBoth(daily, "a", "b")
	if !reflect.DeepEqual(daily["a"], []any{1.0, nil, nil}) || !reflect.DeepEqual(daily["b"], []any{0.0, nil, nil}) {
		t.Fatal(daily)
	}
}

func TestCrawlerMonthlyCoverage(t *testing.T) {
	t.Parallel()

	seoul := time.FixedZone("KST", 9*3600)
	months := []string{"2026-10", "2026-11", "2026-12"}
	for name, tc := range map[string]struct {
		now      time.Time
		december int
		want     []int
	}{
		"every elapsed day":                {time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC), 29, []int{0, 25, 0}},
		"missing days in the open month":   {time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC), 25, []int{0, 25, 25}},
		"next month in Seoul, not in UTC":  {time.Date(2027, 1, 1, 5, 0, 0, 0, seoul), 31, []int{0, 25, 0}},
		"last UTC day missing after Seoul": {time.Date(2027, 1, 1, 5, 0, 0, 0, seoul), 30, []int{0, 25, 30}},
	} {
		payload := app.H{}
		noteCrawlerCoverage(payload, months, []crawlerMonthDays{{"2026-09", 3}, {"2026-10", 31}, {"2026-11", 25}, {"2026-12", tc.december}}, tc.now)
		if want := (map[string][]int{"requests": tc.want}); !reflect.DeepEqual(payload["observed_days"], want) {
			t.Errorf("%s: observed_days=%v, want %v", name, payload["observed_days"], want)
		}
	}
}

func TestOmitUnmatchedMonthsComparesDatesNotCounts(t *testing.T) {
	t.Parallel()

	daily := app.H{
		"timeslots": []string{"2026-10-01", "2026-10-02", "2026-11-01", "2026-11-02", "2026-11-03"},
		"whole":     []any{10.0, nil, 10.0, 20.0, nil},
		"part":      []any{1.0, nil, nil, 2.0, 3.0},
	}
	payload := buildMonthlyPayload(daily, map[string]monthRule{"whole": sumMonthRule, "part": sumMonthRule}, []bool{false, false})
	omitUnmatchedMonths(payload, daily, "part", "whole")
	if !reflect.DeepEqual(payload["part"], []any{1.0, nil}) || !reflect.DeepEqual(payload["whole"], []any{10.0, 30.0}) {
		t.Fatalf("part=%v whole=%v", payload["part"], payload["whole"])
	}
	if want := (map[string][]int{"part": {1, 0}, "whole": {1, 2}}); !reflect.DeepEqual(payload["observed_days"], want) {
		t.Fatalf("observed_days=%v, want %v", payload["observed_days"], want)
	}
}

func TestGSCPositionCoverage(t *testing.T) {
	t.Parallel()

	var rows []statmodels.StatNumeric
	for day := 1; day <= 30; day++ {
		clicks, impressions, position := 1.0, 10.0, 5.0
		row := statmodels.StatNumeric{Timeslot: time.Date(2026, 11, day, 0, 0, 0, 0, time.UTC), Clicks: &clicks, Impressions: &impressions, Position: &position}
		switch day {
		case 1:
			row.Position = nil
		case 2:
			impressions, row.Position = 0, nil
		}
		rows = append(rows, row)
	}
	got := buildGSCMonthlyPayload([]string{"2026-11"}, rows, []bool{false})
	if want := (map[string][]int{"position": {29}}); !reflect.DeepEqual(got["observed_days"], want) {
		t.Fatalf("observed_days=%v, want %v", got["observed_days"], want)
	}
}

func TestOmitUnmatchedMonths(t *testing.T) {
	t.Parallel()

	days := []string{"2026-10-30", "2026-10-31", "2026-11-01", "2026-11-02"}
	for name, tc := range map[string]struct{ part, whole, wantPart, wantWhole []any }{
		"part misses a day":            {[]any{1.0, nil, 1.0, 1.0}, []any{5.0, 5.0, 5.0, 5.0}, []any{nil, 2.0}, []any{10.0, 10.0}},
		"whole misses a day":           {[]any{1.0, 1.0, 1.0, 1.0}, []any{5.0, 5.0, nil, 5.0}, []any{2.0, nil}, []any{10.0, 5.0}},
		"zero is a measurement":        {[]any{0.0, 0.0, 0.0, 1.0}, []any{0.0, 5.0, 0.0, 5.0}, []any{0.0, 1.0}, []any{5.0, 5.0}},
		"part misses a month":          {[]any{nil, nil, 1.0, 1.0}, []any{5.0, 5.0, 5.0, 5.0}, []any{nil, 2.0}, []any{10.0, 10.0}},
		"both sides of a month change": {[]any{1.0, nil, nil, 1.0}, []any{5.0, 5.0, 5.0, 5.0}, []any{nil, nil}, []any{10.0, 10.0}},
	} {
		daily := app.H{"timeslots": days, "part": tc.part, "whole": tc.whole}
		payload := buildMonthlyPayload(daily, map[string]monthRule{"part": sumMonthRule, "whole": sumMonthRule}, []bool{false, false})
		omitUnmatchedMonths(payload, daily, "part", "whole")
		if !reflect.DeepEqual(payload["part"], tc.wantPart) || !reflect.DeepEqual(payload["whole"], tc.wantWhole) {
			t.Errorf("%s: part=%v whole=%v, want %v %v", name, payload["part"], payload["whole"], tc.wantPart, tc.wantWhole)
		}
	}
}

func TestCFProviderTotalsReplaceUnmatchedDays(t *testing.T) {
	t.Parallel()

	daily := app.H{
		"timeslots":          []string{"2026-10-01", "2026-10-02"},
		"sum_requests":       []any{10.0, 10.0},
		"sum_cachedRequests": []any{1.0, nil},
	}
	payload := buildMonthlyPayload(daily, map[string]monthRule{"sum_requests": sumMonthRule, "sum_cachedRequests": sumMonthRule}, []bool{false})
	omitUnmatchedMonths(payload, daily, "sum_cachedRequests", "sum_requests")
	if payload["sum_cachedRequests"].([]any)[0] != nil {
		t.Fatalf("daily fallback kept %v", payload["sum_cachedRequests"])
	}
	requests, cached := uint64(620), uint64(62)
	mergeCFMonthly(payload, []string{"2026-10"}, []statmodels.CFMonthly{{
		Timeslot: "2026-10-01", ThroughDate: "2026-10-31", FetchedAt: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		SumRequests: &requests, SumCachedRequests: &cached, SumPageViews: &requests, SumBytes: &requests, SumCachedBytes: &cached,
	}})
	if !reflect.DeepEqual(payload["sum_requests"], []any{620.0}) || !reflect.DeepEqual(payload["sum_cachedRequests"], []any{62.0}) {
		t.Fatalf("requests=%v cached=%v", payload["sum_requests"], payload["sum_cachedRequests"])
	}
	for name, days := range payload["observed_days"].(map[string][]int) {
		if days[0] != 0 {
			t.Errorf("%s still marked with %d days", name, days[0])
		}
	}
}
