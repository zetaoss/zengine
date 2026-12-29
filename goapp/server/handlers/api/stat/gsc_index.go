package stat

import (
	"net/http"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/server/serverctx"

	"gorm.io/gorm"
)

const (
	coverageCrawledNotIndexed    = "Crawled - currently not indexed"
	coverageDiscoveredNotIndexed = "Discovered - currently not indexed"
)

type gscInspectionDay struct {
	Day        time.Time `gorm:"column:day"`
	Inspected  int64     `gorm:"column:inspected"`
	Indexed    int64     `gorm:"column:indexed"`
	Crawled    int64     `gorm:"column:crawled"`
	Discovered int64     `gorm:"column:discovered"`
}

type gscSitemapDay struct {
	Timeslot       time.Time  `gorm:"column:timeslot"`
	Submitted      int64      `gorm:"column:submitted"`
	Errors         int64      `gorm:"column:errors"`
	LastDownloaded *time.Time `gorm:"column:last_downloaded"`
}

// GSCIndexDaily serves the daily sample of URL inspections and the sitemap snapshots for the last
// dailyDays Pacific dates.
func GSCIndexDaily(c *serverctx.Context) {
	gscLoc, _ := time.LoadLocation("America/Los_Angeles")
	now := time.Now()
	to := dailyEndInLocation(now, gscLoc)
	from := to.AddDate(0, 0, -(dailyDays - 1))
	inspections, sitemaps, err := selectGSCIndex(c.DB, from, to)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	days := dateSlots(from, to)
	payload := buildGSCIndexPayload(days, time.DateOnly, inspections, sitemaps)
	payload["partial"] = dailyPartial(days, now, gscLoc)
	c.JSON(payload)
}

func selectGSCIndex(db *gorm.DB, from, to time.Time) ([]gscInspectionDay, []gscSitemapDay, error) {
	var inspections []gscInspectionDay
	var sitemaps []gscSitemapDay
	if db.Migrator().HasTable("stat_gsc_inspections") {
		err := db.Table("stat_gsc_inspections").
			Select("day, COUNT(*) AS inspected, SUM(verdict = 'PASS') AS indexed, SUM(coverage_state = ?) AS crawled, SUM(coverage_state = ?) AS discovered",
				coverageCrawledNotIndexed, coverageDiscoveredNotIndexed).
			Where("day BETWEEN ? AND ?", from.Format(time.DateOnly), to.Format(time.DateOnly)).
			Group("day").Order("day").Find(&inspections).Error
		if err != nil {
			return nil, nil, err
		}
	}
	if db.Migrator().HasTable("stat_gsc_sitemap_daily") {
		err := db.Table("stat_gsc_sitemap_daily").Select("timeslot, submitted, errors, last_downloaded").
			Where("timeslot BETWEEN ? AND ?", from.Format(time.DateOnly), to.Format(time.DateOnly)).
			Order("timeslot").Find(&sitemaps).Error
		if err != nil {
			return nil, nil, err
		}
	}
	return inspections, sitemaps, nil
}

// buildGSCIndexPayload lays the rows on the timeslots, which are dates or months in the layout;
// slots without data are null. Ratios are percentages of the slot's inspected sample, and the
// sitemap values are the slot's last ones.
func buildGSCIndexPayload(timeslots []string, layout string, inspections []gscInspectionDay, sitemaps []gscSitemapDay) app.H {
	index := map[string]int{}
	for i, slot := range timeslots {
		index[slot] = i
	}
	names := []string{"inspected", "indexed_ratio", "crawled_not_indexed_ratio", "discovered_not_indexed_ratio", "sitemap_submitted", "sitemap_errors"}
	series := emptySeriesByNames(names, len(timeslots))
	percent := func(part, total int64) float64 { return float64(int(float64(part)*10000/float64(total)+0.5)) / 100 }
	totals := make([]gscInspectionDay, len(timeslots))
	for _, r := range inspections {
		i, ok := index[r.Day.Format(layout)]
		if !ok {
			continue
		}
		totals[i].Inspected += r.Inspected
		totals[i].Indexed += r.Indexed
		totals[i].Crawled += r.Crawled
		totals[i].Discovered += r.Discovered
	}
	for i, t := range totals {
		if t.Inspected == 0 {
			continue
		}
		series["inspected"][i] = t.Inspected
		series["indexed_ratio"][i] = percent(t.Indexed, t.Inspected)
		series["crawled_not_indexed_ratio"][i] = percent(t.Crawled, t.Inspected)
		series["discovered_not_indexed_ratio"][i] = percent(t.Discovered, t.Inspected)
	}
	var lastDownloaded any
	for _, r := range sitemaps {
		i, ok := index[r.Timeslot.Format(layout)]
		if !ok {
			continue
		}
		series["sitemap_submitted"][i] = r.Submitted
		series["sitemap_errors"][i] = r.Errors
		if r.LastDownloaded != nil {
			lastDownloaded = r.LastDownloaded.UTC().Format(time.RFC3339)
		}
	}
	resp := mergePayload(timeslots, series, names)
	resp["sitemap_last_downloaded"] = lastDownloaded
	return resp
}

type gscInspectionRow struct {
	InspectedAt   time.Time `gorm:"column:inspected_at"`
	Verdict       string    `gorm:"column:verdict"`
	CoverageState string    `gorm:"column:coverage_state"`
}

// GSCIndexHourly serves the last 48 UTC hours: inspected is the hour's count, the ratios cover
// the 24 hours ending with the hour (a sample of about a day's inspections), and the sitemap
// values are those of the hour's Pacific date.
func GSCIndexHourly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := hourlyEndUTC(now, 0)
	from := to.Add(-47 * time.Hour)
	gscLoc, _ := time.LoadLocation("America/Los_Angeles")
	var rows []gscInspectionRow
	var sitemaps []gscSitemapDay
	if c.DB.Migrator().HasTable("stat_gsc_inspections") {
		err := c.DB.Table("stat_gsc_inspections").Select("inspected_at, verdict, coverage_state").
			Where("inspected_at >= ? AND inspected_at < ?", from.Add(-23*time.Hour).Format(time.DateTime), to.Add(time.Hour).Format(time.DateTime)).
			Find(&rows).Error
		if err != nil {
			http.Error(c.W, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	if c.DB.Migrator().HasTable("stat_gsc_sitemap_daily") {
		err := c.DB.Table("stat_gsc_sitemap_daily").Select("timeslot, submitted, errors, last_downloaded").
			Where("timeslot BETWEEN ? AND ?", from.In(gscLoc).Format(time.DateOnly), to.In(gscLoc).Format(time.DateOnly)).
			Find(&sitemaps).Error
		if err != nil {
			http.Error(c.W, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	payload := buildGSCIndexHourlyPayload(from, to, gscLoc, rows, sitemaps)
	payload["partial"] = hourlyPartial(payload["timeslots"].([]string), now)
	c.JSON(payload)
}

func buildGSCIndexHourlyPayload(from, to time.Time, loc *time.Location, rows []gscInspectionRow, sitemaps []gscSitemapDay) app.H {
	byDate := map[string]gscSitemapDay{}
	var lastDownloaded any
	for _, s := range sitemaps {
		byDate[s.Timeslot.Format(time.DateOnly)] = s
		if s.LastDownloaded != nil {
			lastDownloaded = s.LastDownloaded.UTC().Format(time.RFC3339)
		}
	}
	timeslots := []string{}
	names := []string{"inspected", "indexed_ratio", "crawled_not_indexed_ratio", "discovered_not_indexed_ratio", "sitemap_submitted", "sitemap_errors"}
	var slots []time.Time
	for t := from; !t.After(to); t = t.Add(time.Hour) {
		slots = append(slots, t)
		timeslots = append(timeslots, t.UTC().Format(time.RFC3339))
	}
	series := emptySeriesByNames(names, len(slots))
	percent := func(part, total int64) float64 { return float64(int(float64(part)*10000/float64(total)+0.5)) / 100 }
	for i, t := range slots {
		end := t.Add(time.Hour)
		var hour, total, indexed, crawled, discovered int64
		for _, r := range rows {
			at := r.InspectedAt.UTC()
			if !at.Before(t) && at.Before(end) {
				hour++
			}
			if at.Before(end.Add(-24*time.Hour)) || !at.Before(end) {
				continue
			}
			total++
			if r.Verdict == "PASS" {
				indexed++
			}
			switch r.CoverageState {
			case coverageCrawledNotIndexed:
				crawled++
			case coverageDiscoveredNotIndexed:
				discovered++
			}
		}
		if hour > 0 {
			series["inspected"][i] = hour
		}
		if total > 0 {
			series["indexed_ratio"][i] = percent(indexed, total)
			series["crawled_not_indexed_ratio"][i] = percent(crawled, total)
			series["discovered_not_indexed_ratio"][i] = percent(discovered, total)
		}
		if s, ok := byDate[t.In(loc).Format(time.DateOnly)]; ok {
			series["sitemap_submitted"][i] = s.Submitted
			series["sitemap_errors"][i] = s.Errors
		}
	}
	resp := mergePayload(timeslots, series, names)
	resp["sitemap_last_downloaded"] = lastDownloaded
	return resp
}
