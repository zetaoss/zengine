package ga

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestResolveGAMonthRange(t *testing.T) {
	t.Parallel()

	newYearInSeoul := time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC)
	s, u, err := resolveGAMonthRange(newYearInSeoul, 0, MonthlyInput{})
	if err != nil || s != "2024-01" || u != "2027-01" {
		t.Fatalf("backfill: %s..%s err=%v", s, u, err)
	}
	s, u, err = resolveGAMonthRange(newYearInSeoul.Add(6*time.Hour), 10, MonthlyInput{})
	if err != nil || s != "2026-12" || u != "2027-01" {
		t.Fatalf("regular: %s..%s err=%v", s, u, err)
	}
}

func TestReportMonthlyStrict(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ga/report" || r.URL.Query().Get("interval") != "month" || r.URL.Query().Get("since") != "2026-10" || r.URL.Query().Get("until") != "2026-11" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = io.WriteString(w, `{"status":"ok","result":[{"timeslot":"2026-10","active_users":0,"sessions":0,"screen_page_views":0,"through_date":"2026-10-31"}]}`)
	}))
	defer srv.Close()

	rows, err := reportMonthly(t.Context(), srv.URL, "2026-10", "2026-11", time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC))
	if err != nil || len(rows) != 1 || rows[0].Timeslot != "2026-10-01" || rows[0].ActiveUsers != 0 {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}

	srvMissing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"status":"ok","result":[{"timeslot":"2026-10","sessions":1,"screen_page_views":2,"through_date":"2026-10-31"}]}`)
	}))
	defer srvMissing.Close()
	if _, err := reportMonthly(t.Context(), srvMissing.URL, "2026-10", "2026-10", time.Now()); err == nil {
		t.Fatal("expected error when active_users is missing")
	}
}

func TestSeoulMonthBoundary(t *testing.T) {
	t.Parallel()
	for _, hour := range []int{10, 14, 15} {
		_, end, err := resolveGAMonthRange(time.Date(2026, 12, 31, hour, 59, 0, 0, time.UTC), 1, MonthlyInput{})
		want := "2026-12"
		if hour >= 15 {
			want = "2027-01"
		}
		if err != nil || end != want {
			t.Fatalf("hour %d: %s %v", hour, end, err)
		}
	}
}
