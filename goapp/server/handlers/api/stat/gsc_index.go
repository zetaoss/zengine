package stat

import (
	"net/http"
	"strconv"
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

// GSCIndex serves the daily sample of URL inspections and the sitemap snapshots for the last
// {days} Pacific dates (14 or 240).
func GSCIndex(c *serverctx.Context) {
	days, err := strconv.Atoi(c.R.PathValue("days"))
	if err != nil || (days != 14 && days != 240) {
		http.NotFound(c.W, c.R)
		return
	}
	gscLoc, _ := time.LoadLocation("America/Los_Angeles")
	to := dailyEndInLocation(time.Now(), gscLoc)
	from := to.AddDate(0, 0, -(days - 1))
	inspections, sitemaps, err := selectGSCIndex(c.DB, from, to)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildGSCIndexPayload(from, to, inspections, sitemaps))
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

// buildGSCIndexPayload lays the rows on the dates from..to; dates without data are null. Ratios
// are percentages of the day's inspected sample.
func buildGSCIndexPayload(from, to time.Time, inspections []gscInspectionDay, sitemaps []gscSitemapDay) app.H {
	timeslots := []string{}
	index := map[string]int{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		index[d.Format(time.DateOnly)] = len(timeslots)
		timeslots = append(timeslots, d.Format(time.DateOnly))
	}
	names := []string{"inspected", "indexed_ratio", "crawled_not_indexed_ratio", "discovered_not_indexed_ratio", "sitemap_submitted", "sitemap_errors"}
	series := emptySeriesByNames(names, len(timeslots))
	percent := func(part, total int64) float64 { return float64(int(float64(part)*10000/float64(total)+0.5)) / 100 }
	for _, r := range inspections {
		i, ok := index[r.Day.Format(time.DateOnly)]
		if !ok || r.Inspected == 0 {
			continue
		}
		series["inspected"][i] = r.Inspected
		series["indexed_ratio"][i] = percent(r.Indexed, r.Inspected)
		series["crawled_not_indexed_ratio"][i] = percent(r.Crawled, r.Inspected)
		series["discovered_not_indexed_ratio"][i] = percent(r.Discovered, r.Inspected)
	}
	var lastDownloaded any
	for _, r := range sitemaps {
		i, ok := index[r.Timeslot.Format(time.DateOnly)]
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
