package stat

import (
	"testing"
	"time"
)

func TestBuildGSCIndexPayload(t *testing.T) {
	t.Parallel()

	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	last := time.Date(2026, 12, 5, 9, 0, 0, 0, time.UTC)
	payload := buildGSCIndexPayload(dateSlots(day(3), day(5)), time.DateOnly,
		[]gscInspectionDay{{Day: day(4), Inspected: 200, Indexed: 123, Crawled: 40, Discovered: 7}, {Day: day(5)}},
		[]gscSitemapDay{{Timeslot: day(5), Submitted: 31000, Errors: 0, LastDownloaded: &last}},
	)

	if ts := payload["timeslots"].([]string); len(ts) != 3 || ts[0] != "2026-12-03" || ts[2] != "2026-12-05" {
		t.Fatalf("timeslots=%v", ts)
	}
	want := map[string][]any{
		"inspected":                    {nil, int64(200), nil},
		"indexed_ratio":                {nil, 61.5, nil},
		"crawled_not_indexed_ratio":    {nil, 20.0, nil},
		"discovered_not_indexed_ratio": {nil, 3.5, nil},
		"sitemap_submitted":            {nil, nil, int64(31000)},
		"sitemap_errors":               {nil, nil, int64(0)},
	}
	for name, values := range want {
		got := payload[name].([]any)
		for i := range values {
			if got[i] != values[i] {
				t.Errorf("%s=%v, want %v", name, got, values)
				break
			}
		}
	}
	if payload["sitemap_last_downloaded"] != "2026-12-05T09:00:00Z" {
		t.Errorf("last=%v", payload["sitemap_last_downloaded"])
	}
}

func TestBuildGSCIndexHourlyPayload(t *testing.T) {
	t.Parallel()

	loc, _ := time.LoadLocation("America/Los_Angeles")
	from := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	to := from.Add(2 * time.Hour)
	at := func(h, m int) time.Time { return from.Add(time.Duration(h)*time.Hour + time.Duration(m)*time.Minute) }
	rows := []gscInspectionRow{
		{InspectedAt: at(-23, 30), Verdict: "PASS"}, // in the 24 hours ending 01:00 only
		{InspectedAt: at(0, 10), Verdict: "NEUTRAL", CoverageState: coverageCrawledNotIndexed},
		{InspectedAt: at(0, 50), Verdict: "PASS"},
		{InspectedAt: at(2, 5), Verdict: "NEUTRAL", CoverageState: coverageDiscoveredNotIndexed},
	}
	payload := buildGSCIndexHourlyPayload(from, to, loc, rows, []gscSitemapDay{{Timeslot: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC), Submitted: 31000}})

	want := map[string][]any{
		"inspected":                    {int64(2), nil, int64(1)},
		"indexed_ratio":                {66.67, 100.0 * 1 / 2, 33.33},
		"crawled_not_indexed_ratio":    {33.33, 50.0, 33.33},
		"discovered_not_indexed_ratio": {0.0, 0.0, 33.33},
		"sitemap_submitted":            {int64(31000), int64(31000), int64(31000)},
	}
	for name, values := range want {
		got := payload[name].([]any)
		for i := range values {
			if got[i] != values[i] {
				t.Errorf("%s=%v, want %v", name, got, values)
				break
			}
		}
	}
	if ts := payload["timeslots"].([]string); len(ts) != 3 || ts[0] != "2026-12-05T00:00:00Z" {
		t.Errorf("timeslots=%v", ts)
	}
}
