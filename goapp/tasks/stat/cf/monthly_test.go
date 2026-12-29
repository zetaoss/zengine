package cf

import (
	"testing"
	"time"
)

func TestResolveCFMonthRange(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 29, 15, 0, 0, 0, time.UTC)
	s, u, err := resolveCFMonthRange(now, 0, MonthlyInput{})
	if err != nil || s.Format("2006-01") != "2026-01" || u.Format("2006-01") != "2026-12" {
		t.Fatalf("backfill: %s..%s err=%v", s.Format("2006-01"), u.Format("2006-01"), err)
	}
	s, u, err = resolveCFMonthRange(now, 5, MonthlyInput{})
	if err != nil || s.Format("2006-01") != "2026-11" || u.Format("2006-01") != "2026-12" {
		t.Fatalf("regular: %s..%s err=%v", s.Format("2006-01"), u.Format("2006-01"), err)
	}
	if _, _, err := resolveCFMonthRange(now, 5, MonthlyInput{Since: "2026-12", Until: "2026-11"}); err == nil {
		t.Fatal("expected error for reversed range")
	}
}

func TestParseCFMonthlyGroup(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 29, 15, 30, 45, 0, time.UTC)
	if _, ok, err := parseCFMonthlyGroup("2026-10", nil, now); err != nil || ok {
		t.Fatalf("empty: ok=%v err=%v", ok, err)
	}
	row, ok, err := parseCFMonthlyGroup("2026-10", []Group{{Timeslot: "2026-10", ThroughDate: "2026-10-31", Metrics: map[string]string{"uniq_uniques": "0"}}}, now)
	if err != nil || !ok || row.Timeslot != "2026-10-01" || row.UniqUniques != 0 || row.ThroughDate != "2026-10-31" {
		t.Fatalf("zero: row=%+v ok=%v err=%v", row, ok, err)
	}
	if _, _, err := parseCFMonthlyGroup("2026-10", []Group{{Timeslot: "2026-10", ThroughDate: "2026-10-31", Metrics: map[string]string{}}}, now); err == nil {
		t.Fatal("expected error for missing uniq_uniques")
	}
	if _, _, err := parseCFMonthlyGroup("2026-10", []Group{{Timeslot: "2026-10", ThroughDate: "bad", Metrics: map[string]string{"uniq_uniques": "1"}}}, now); err == nil {
		t.Fatal("expected error for bad through_date")
	}
}
