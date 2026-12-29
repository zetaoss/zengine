package statmodels

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The GA4 property and bob use this calendar. Do not silently shift month
// boundaries to UTC if the runtime lacks zone data.
var GAZone = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		return time.FixedZone("KST", 9*3600)
	}
	return loc
}()

// A last-day snapshot taken before midnight is still a partial month.
// DATE columns may be returned by the driver as RFC3339 strings.
func MonthCovered(month, through string, fetched time.Time, loc *time.Location) bool {
	if len(through) < 10 {
		return false
	}
	start, err := time.ParseInLocation("2006-01", month, loc)
	if err != nil {
		return false
	}
	end := start.AddDate(0, 1, 0)
	return through[:10] == end.AddDate(0, 0, -1).Format(time.DateOnly) && !fetched.Before(end)
}

func ValidMonthRange(month, through string, now time.Time) bool {
	_, err := time.Parse(time.DateOnly, through)
	return err == nil && through[:7] == month && through <= now.Format(time.DateOnly)
}

// MariaDB updates assignments left to right. Keep the two ordering columns
// last so every metric uses the same decision, even for downward corrections.
func MonthlyConflict(columns ...string) clause.OnConflict {
	var updates clause.Set
	for _, col := range append(columns, "fetched_at", "through_date") {
		updates = append(updates, clause.Assignment{Column: clause.Column{Name: col}, Value: gorm.Expr(
			"IF(VALUES(through_date) > through_date OR (VALUES(through_date) = through_date AND VALUES(fetched_at) >= fetched_at), VALUES(?), ?)", clause.Column{Name: col}, clause.Column{Name: col})})
	}
	return clause.OnConflict{Columns: []clause.Column{{Name: "timeslot"}}, DoUpdates: updates}
}
