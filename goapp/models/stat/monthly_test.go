package statmodels

import (
	"testing"
	"time"
)

func TestCalendarMonthCoverage(t *testing.T) {
	t.Parallel()
	end := time.Date(2024, 2, 29, 15, 0, 0, 0, time.UTC)
	if !MonthCovered("2024-02", "2024-02-29", end, GAZone) ||
		MonthCovered("2024-02", "2024-02-29", end, time.UTC) ||
		MonthCovered("2024-02", "2024-02-29", end.Add(-time.Second), GAZone) ||
		MonthCovered("2024-02", "2024-02-28", end, GAZone) {
		t.Fatal("coverage must include the final local day after it closes")
	}
	for _, date := range []string{"2024-01-31", "2024-02-30", "", "2024-02-29"} {
		if ValidMonthRange("2024-02", date, end.AddDate(0, 0, -1)) {
			t.Fatal(date)
		}
	}
}
