package stat

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/server/serverctx"

	"gorm.io/gorm"
)

func hourlyPartial(slots []string, now time.Time) []bool {
	out := make([]bool, len(slots))
	nowUTC := now.UTC()
	for i, s := range slots {
		if t, err := time.Parse(time.RFC3339, s); err == nil {
			out[i] = t.Add(time.Hour).After(nowUTC)
		}
	}
	return out
}

func dailyPartial(slots []string, now time.Time, loc *time.Location) []bool {
	today := now.In(loc).Format(time.DateOnly)
	out := make([]bool, len(slots))
	for i, s := range slots {
		out[i] = s >= today
	}
	return out
}

func monthlyPartial(slots []string, now time.Time, loc *time.Location) []bool {
	cur := now.In(loc).Format(monthLayout)
	out := make([]bool, len(slots))
	for i, s := range slots {
		out[i] = s >= cur
	}
	return out
}

func trimFirstSlot(ext app.H, names []string) (app.H, map[string]any) {
	prev := make(map[string]any, len(names))
	out := app.H{}
	if ts, ok := ext["timeslots"].([]string); ok && len(ts) > 1 {
		out["timeslots"] = ts[1:]
	} else {
		out["timeslots"] = []string{}
	}
	if p, ok := ext["partial"].([]bool); ok && len(p) > 1 {
		out["partial"] = p[1:]
	}
	for _, name := range names {
		if vals, ok := ext[name].([]any); ok && len(vals) > 1 {
			prev[name] = vals[0]
			out[name] = vals[1:]
		} else {
			prev[name] = nil
			out[name] = []any{}
		}
	}
	return out, prev
}

func CFHourly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := hourlyEndUTC(now, 10)
	from := to.Add(-47 * time.Hour)
	rows, err := selectCFRows(c.DB, []string{"stat_cf_hourly"}, from, to, false)
	if err != nil {
		statError(c.W)
		return
	}
	payload := buildCFHourlyPayload(from, to, rows)
	payload["partial"] = hourlyPartial(payload["timeslots"].([]string), now)
	c.JSON(payload)
}

func CFDaily(c *serverctx.Context) {
	now := time.Now().UTC()
	to := dailyEndUTC(now)
	from := to.AddDate(0, 0, -(dailyDays - 1))
	rows, err := selectCFRows(c.DB, []string{"stat_cf_daily"}, from, to, true)
	if err != nil {
		statError(c.W)
		return
	}
	payload := buildCFDailyPayload(from, to, rows)
	payload["partial"] = dailyPartial(payload["timeslots"].([]string), now, time.UTC)
	c.JSON(payload)
}

// GA dates are in the property's time zone, so the range ends at the latest stored date.
func gaDailyEnd(db *gorm.DB) time.Time {
	var latest sql.NullTime
	if err := db.Raw("SELECT MAX(timeslot) FROM stat_ga_daily").Scan(&latest).Error; err == nil && latest.Valid {
		return dailyEndUTC(latest.Time)
	}
	return dailyEndUTC(time.Now().UTC())
}

func GAHourly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := hourlyEndUTC(now, 10)
	from := to.Add(-47 * time.Hour)
	rows, err := selectNumericRows(c.DB, "stat_ga_hourly", statmodels.StatGAMetricNames, from, to, false)
	if err != nil {
		statError(c.W)
		return
	}
	payload := buildNumericHourlyPayload(from, to, rows, statmodels.StatGAMetricNames, pickGA)
	payload["partial"] = hourlyPartial(payload["timeslots"].([]string), now)
	c.JSON(payload)
}

func GADaily(c *serverctx.Context) {
	now := time.Now()
	to := gaDailyEnd(c.DB)
	from := to.AddDate(0, 0, -(dailyDays - 1))
	rows, err := selectNumericRows(c.DB, "stat_ga_daily", statmodels.StatGAMetricNames, from, to, true)
	if err != nil {
		statError(c.W)
		return
	}
	payload := buildNumericDailyPayload(from, to, rows, statmodels.StatGAMetricNames, pickGA)
	payload["partial"] = dailyPartial(payload["timeslots"].([]string), now, statmodels.GAZone)
	c.JSON(payload)
}

func GSCHourly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := hourlyEndUTC(now, 10)
	from := to.Add(-47 * time.Hour)
	rows, err := selectNumericRows(c.DB, "stat_gsc_hourly", statmodels.StatGSCMetricNames, from, to, false)
	if err != nil {
		statError(c.W)
		return
	}
	payload := buildNumericHourlyPayload(from, to, rows, statmodels.StatGSCMetricNames, pickGSC)
	payload["partial"] = hourlyPartial(payload["timeslots"].([]string), now)
	c.JSON(payload)
}

func GSCDaily(c *serverctx.Context) {
	gscLoc, _ := time.LoadLocation("America/Los_Angeles")
	now := time.Now()
	to := dailyEndInLocation(now, gscLoc)
	from := to.AddDate(0, 0, -(dailyDays - 1))
	rows, err := selectNumericRows(c.DB, "stat_gsc_daily", statmodels.StatGSCMetricNames, from, to, true)
	if err != nil {
		statError(c.W)
		return
	}
	payload := buildNumericDailyPayload(from, to, rows, statmodels.StatGSCMetricNames, pickGSC)
	payload["partial"] = dailyPartial(payload["timeslots"].([]string), now, gscLoc)
	c.JSON(payload)
}

func MWHourly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := hourlyEndUTC(now, 10)
	from := to.Add(-47 * time.Hour)
	prevFrom := from.Add(-time.Hour)
	rows, err := selectNumericRows(c.DB, "stat_mw_hourly", statmodels.StatMWMetricNames, prevFrom, to, false)
	if err != nil {
		statError(c.W)
		return
	}
	ext := buildNumericHourlyPayload(prevFrom, to, rows, statmodels.StatMWMetricNames, pickMW)
	ext["partial"] = hourlyPartial(ext["timeslots"].([]string), now)
	payload, prevValues := trimFirstSlot(ext, statmodels.StatMWMetricNames)
	payload["prev_values"] = prevValues
	c.JSON(payload)
}

func MWDaily(c *serverctx.Context) {
	now := time.Now().UTC()
	to := dailyEndUTC(now)
	from := to.AddDate(0, 0, -(dailyDays - 1))
	prevFrom := from.AddDate(0, 0, -1)
	rows, err := selectNumericRows(c.DB, "stat_mw_daily", statmodels.StatMWMetricNames, prevFrom, to, true)
	if err != nil {
		statError(c.W)
		return
	}
	ext := buildNumericDailyPayload(prevFrom, to, rows, statmodels.StatMWMetricNames, pickMW)
	ext["partial"] = dailyPartial(ext["timeslots"].([]string), now, time.UTC)
	payload, prevValues := trimFirstSlot(ext, statmodels.StatMWMetricNames)
	payload["prev_values"] = prevValues
	c.JSON(payload)
}

func pickGA(row statmodels.StatNumeric, name string) *float64 {
	switch name {
	case "active_users":
		return row.ActiveUsers
	case "screen_page_views":
		return row.ScreenPageViews
	case "sessions":
		return row.Sessions
	default:
		return nil
	}
}

func pickGSC(row statmodels.StatNumeric, name string) *float64 {
	switch name {
	case "clicks":
		return row.Clicks
	case "impressions":
		return row.Impressions
	case "ctr":
		return row.Ctr
	case "position":
		return row.Position
	default:
		return nil
	}
}

func pickMW(row statmodels.StatNumeric, name string) *float64 {
	switch name {
	case "pages":
		return row.Pages
	case "articles":
		return row.Articles
	case "edits":
		return row.Edits
	case "images":
		return row.Images
	case "users":
		return row.Users
	case "activeusers":
		return row.ActiveUsersMW
	case "admins":
		return row.Admins
	case "jobs":
		return row.Jobs
	case "main_pages":
		return row.MainPages
	case "main_lt300":
		return row.MainLt300
	case "main_lt600":
		return row.MainLt600
	default:
		return nil
	}
}

func selectCFRows(db *gorm.DB, tables []string, from time.Time, to time.Time, dateOnly bool) ([]statmodels.StatCF, error) {
	merged := map[string]statmodels.StatCF{}
	for _, table := range tables {
		if !db.Migrator().HasTable(table) {
			continue
		}
		rows := make([]statmodels.StatCF, 0, 512)
		q := db.Table(table).Select("timeslot", "name", "value").Where("name IN ?", statmodels.StatCFMetricNames)
		if dateOnly {
			q = q.Where("DATE(timeslot) >= ?", from.Format("2006-01-02")).Where("DATE(timeslot) <= ?", to.Format("2006-01-02"))
		} else {
			q = q.Where("timeslot BETWEEN ? AND ?", from.Format("2006-01-02 15:04:05"), to.Format("2006-01-02 15:04:05"))
		}
		if err := q.Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			merged[row.Timeslot.Format("2006-01-02 15:04:05")+"-"+row.Name] = row
		}
	}
	out := make([]statmodels.StatCF, 0, len(merged))
	for _, row := range merged {
		out = append(out, row)
	}
	return out, nil
}

func selectNumericRows(db *gorm.DB, table string, columns []string, from time.Time, to time.Time, dateOnly bool) ([]statmodels.StatNumeric, error) {
	if !db.Migrator().HasTable(table) {
		return nil, nil
	}
	selectCols := append([]string{"timeslot"}, columns...)
	rows := make([]statmodels.StatNumeric, 0, 256)
	q := db.Table(table).Select(selectCols).Order("timeslot")
	if dateOnly {
		q = q.Where("DATE(timeslot) >= ?", from.Format("2006-01-02")).Where("DATE(timeslot) <= ?", to.Format("2006-01-02"))
	} else {
		q = q.Where("timeslot BETWEEN ? AND ?", from.Format("2006-01-02 15:04:05"), to.Format("2006-01-02 15:04:05"))
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func buildCFHourlyPayload(from time.Time, to time.Time, rows []statmodels.StatCF) app.H {
	timeslots := make([]string, 0, 48)
	indexByTimeslot := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.Add(time.Hour) {
		k := cursor.UTC().Format(time.RFC3339)
		indexByTimeslot[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(statmodels.StatCFMetricNames, len(timeslots))
	for _, row := range rows {
		timeslot := row.Timeslot.UTC().Format(time.RFC3339)
		idx, ok := indexByTimeslot[timeslot]
		if !ok {
			continue
		}
		values, ok := series[row.Name]
		if !ok {
			continue
		}
		values[idx] = parseJSONValue(row.Value)
		series[row.Name] = values
	}
	return mergePayload(timeslots, series, statmodels.StatCFMetricNames)
}

func buildCFDailyPayload(from time.Time, to time.Time, rows []statmodels.StatCF) app.H {
	timeslots := make([]string, 0, 90)
	indexByDate := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.AddDate(0, 0, 1) {
		k := cursor.Format("2006-01-02")
		indexByDate[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(statmodels.StatCFMetricNames, len(timeslots))
	for _, row := range rows {
		dateKey := row.Timeslot.Format("2006-01-02")
		idx, ok := indexByDate[dateKey]
		if !ok {
			continue
		}
		values, ok := series[row.Name]
		if !ok {
			continue
		}
		values[idx] = parseJSONValue(row.Value)
		series[row.Name] = values
	}
	return mergePayload(timeslots, series, statmodels.StatCFMetricNames)
}

func buildNumericHourlyPayload(from time.Time, to time.Time, rows []statmodels.StatNumeric, names []string, pick func(statmodels.StatNumeric, string) *float64) app.H {
	timeslots := make([]string, 0, 48)
	indexByTimeslot := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.Add(time.Hour) {
		k := cursor.UTC().Format(time.RFC3339)
		indexByTimeslot[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(names, len(timeslots))
	for _, row := range rows {
		timeslot := row.Timeslot.UTC().Format(time.RFC3339)
		idx, ok := indexByTimeslot[timeslot]
		if !ok {
			continue
		}
		for _, name := range names {
			if v := pick(row, name); v != nil {
				series[name][idx] = *v
			}
		}
	}
	return mergePayload(timeslots, series, names)
}

func buildNumericDailyPayload(from time.Time, to time.Time, rows []statmodels.StatNumeric, names []string, pick func(statmodels.StatNumeric, string) *float64) app.H {
	timeslots := make([]string, 0, 90)
	indexByDate := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.AddDate(0, 0, 1) {
		k := cursor.Format("2006-01-02")
		indexByDate[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(names, len(timeslots))
	for _, row := range rows {
		dateKey := row.Timeslot.Format("2006-01-02")
		idx, ok := indexByDate[dateKey]
		if !ok {
			continue
		}
		for _, name := range names {
			if v := pick(row, name); v != nil {
				series[name][idx] = *v
			}
		}
	}
	return mergePayload(timeslots, series, names)
}

func emptySeriesByNames(names []string, size int) map[string][]any {
	series := map[string][]any{}
	for _, name := range names {
		series[name] = make([]any, size)
	}
	return series
}

func mergePayload(timeslots []string, series map[string][]any, orderedNames []string) app.H {
	resp := app.H{"timeslots": timeslots}
	for _, name := range orderedNames {
		resp[name] = series[name]
	}
	return resp
}

func parseJSONValue(raw string) any {
	if raw == "" {
		return nil
	}
	var out any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

func hourlyEndUTC(now time.Time, readyMinute int) time.Time {
	current := now.UTC()
	end := time.Date(current.Year(), current.Month(), current.Day(), current.Hour(), 0, 0, 0, time.UTC)
	if current.Minute() < readyMinute {
		end = end.Add(-time.Hour)
	}
	return end
}

func dailyEndUTC(now time.Time) time.Time {
	current := now.UTC()
	return time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, time.UTC)
}

func dailyEndInLocation(now time.Time, loc *time.Location) time.Time {
	current := now.In(loc)
	return time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, loc)
}

func statError(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
