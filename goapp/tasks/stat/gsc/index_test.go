package gsc

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zetaoss/zengine/goapp/models/stat"
)

type memInspections struct {
	before int64
	rows   []statmodels.GSCInspection
}

func (m *memInspections) CountDay(string) (int64, error) { return m.before + int64(len(m.rows)), nil }
func (m *memInspections) Add(row *statmodels.GSCInspection) error {
	m.rows = append(m.rows, *row)
	return nil
}

func newInspectTask(now time.Time) (*InspectTask, *int) {
	slept := 0
	return &InspectTask{
		now:   func() time.Time { return now },
		sleep: func(context.Context, time.Duration) error { slept++; return nil },
	}, &slept
}

func pagesN(n int) []samplePage {
	out := make([]samplePage, n)
	for i := range out {
		out[i] = samplePage{PageID: int64(i + 1), Title: "P", CanonicalURL: "https://example.com/wiki/P"}
	}
	return out
}

func TestInspectRun(t *testing.T) {
	var gotURLs []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotURLs = append(gotURLs, r.URL.Query().Get("url"))
		_, _ = io.WriteString(w, `{"status":"ok","result":{"verdict":"NEUTRAL","coverage_state":"Crawled - currently not indexed","last_crawl_time":"2026-12-01T03:04:05Z"}}`)
	}))
	defer srv.Close()

	// 2026-12-06 07:59:30 UTC is 23:59:30 on Dec 5 in Los Angeles, when all 200 are due.
	task, slept := newInspectTask(time.Date(2026, 12, 6, 7, 59, 30, 0, time.UTC))
	store := &memInspections{before: 200 - 3}
	asked := 0
	out, err := task.run(context.Background(), store, srv.URL, 200, func(_ context.Context, n int) ([]samplePage, error) {
		asked = n
		return pagesN(n), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if asked != 3 || len(store.rows) != 3 || len(gotURLs) != 3 || *slept != 2 {
		t.Fatalf("asked=%d rows=%d calls=%d slept=%d", asked, len(store.rows), len(gotURLs), *slept)
	}
	r := store.rows[0]
	if r.Day != "2026-12-05" || r.InspectedAt != "2026-12-06 07:59:30" || r.CoverageState != "Crawled - currently not indexed" || r.LastCrawlTime == nil || *r.LastCrawlTime != "2026-12-01 03:04:05" {
		t.Errorf("row=%+v", r)
	}
	if out["total"] != 200 {
		t.Errorf("out=%v", out)
	}

	// The day's target is reached: nothing is sampled or inspected.
	asked = -1
	if _, err := task.run(context.Background(), store, srv.URL, 200, func(context.Context, int) ([]samplePage, error) { asked = 0; return nil, nil }); err != nil || asked != -1 {
		t.Errorf("full day: err=%v asked=%d", err, asked)
	}
}

func TestInspectRunStopsOnQuota(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"status":"error","error":"gsc url inspection api: 429"}`)
			return
		}
		_, _ = io.WriteString(w, `{"status":"ok","result":{"verdict":"PASS","coverage_state":"Submitted and indexed"}}`)
	}))
	defer srv.Close()

	task, _ := newInspectTask(time.Date(2026, 12, 5, 20, 0, 0, 0, time.UTC))
	store := &memInspections{}
	out, err := task.run(context.Background(), store, srv.URL, 200, func(_ context.Context, n int) ([]samplePage, error) { return pagesN(n), nil })
	if err != nil || calls != 2 || len(store.rows) != 1 || out["quota"] != "exceeded" {
		t.Fatalf("err=%v calls=%d rows=%d out=%v", err, calls, len(store.rows), out)
	}

	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = io.WriteString(w, `{"status":"error","error":"gsc url inspection api: 500"}`)
	})
	if _, err := task.run(context.Background(), store, srv.URL, 200, func(_ context.Context, n int) ([]samplePage, error) { return pagesN(n), nil }); err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("other errors fail the run: %v", err)
	}
}

func TestRandomArticles(t *testing.T) {
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = io.WriteString(w, `{"query":{"pages":[{"pageid":7,"title":"A","canonicalurl":"https://example.com/wiki/A"},{"pageid":0,"title":"B"}]}}`)
	}))
	defer srv.Close()

	pages, err := randomArticles(context.Background(), srv.URL, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 || pages[0] != (samplePage{PageID: 7, Title: "A", CanonicalURL: "https://example.com/wiki/A"}) {
		t.Errorf("pages=%+v", pages)
	}
	for _, want := range []string{"generator=random", "grnnamespace=0", "grnfilterredir=nonredirects", "grnlimit=10", "inprop=url"} {
		if !strings.Contains(query, want) {
			t.Errorf("query %q lacks %s", query, want)
		}
	}
}

func TestSummarizeSitemaps(t *testing.T) {
	row := summarizeSitemaps("2026-12-05", []sitemap{
		{Path: "i", IsIndex: true, LastDownloaded: "2026-12-04T11:00:00Z", Errors: 1},
		{Path: "a", Submitted: 1000, Warnings: 2, LastDownloaded: "2026-12-05T01:00:00-08:00"},
		{Path: "b", Submitted: 500, IsPending: true},
	})
	if row.Timeslot != "2026-12-05" || row.Sitemaps != 2 || row.Submitted != 1500 || row.Errors != 1 || row.Warnings != 2 || row.Pending != 1 ||
		row.LastDownloaded == nil || *row.LastDownloaded != "2026-12-05 09:00:00" {
		t.Errorf("row=%+v last=%v", row, row.LastDownloaded)
	}
	if empty := summarizeSitemaps("2026-12-05", nil); empty.LastDownloaded != nil || empty.Sitemaps != 0 {
		t.Errorf("empty=%+v", empty)
	}
}

func TestDueBy(t *testing.T) {
	at := func(h, m int) time.Time { return time.Date(2026, 12, 5, h, m, 0, 0, pacific) }
	for _, c := range []struct {
		now  time.Time
		want int
	}{
		{at(0, 0), 1},
		{at(0, 5), 1},
		{at(6, 0), 50},
		{at(12, 0), 100},
		{at(23, 59), 200},
		// 2026-03-08 has 23 hours in Los Angeles: noon is 11 of them.
		{time.Date(2026, 3, 8, 12, 0, 0, 0, pacific), 96},
	} {
		if got := dueBy(c.now, 200); got != c.want {
			t.Errorf("dueBy(%s)=%d, want %d", c.now, got, c.want)
		}
	}
}

func TestInspectRunSpreadsOverDay(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"status":"ok","result":{"verdict":"PASS"}}`)
	}))
	defer srv.Close()
	// 06:00 in Los Angeles: 50 are due; 47 are done, so 3 more.
	task, _ := newInspectTask(time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC))
	store := &memInspections{before: 47}
	asked := 0
	if _, err := task.run(context.Background(), store, srv.URL, 200, func(_ context.Context, n int) ([]samplePage, error) {
		asked = n
		return pagesN(n), nil
	}); err != nil || asked != 3 || len(store.rows) != 3 {
		t.Fatalf("err=%v asked=%d rows=%d", err, asked, len(store.rows))
	}
}
