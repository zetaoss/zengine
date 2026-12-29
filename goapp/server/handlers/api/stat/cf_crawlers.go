package stat

import (
	"net/http"
	"slices"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/server/serverctx"

	"gorm.io/gorm"
)

// crawlerBots are bob's names for Cloudflare-verified search engine crawlers, in display order.
var crawlerBots = []string{"google", "bing", "naver", "yandex", "apple", "other"}

type crawlerSlotRow struct {
	Slot     string `gorm:"column:slot"`
	Bot      string `gorm:"column:bot"`
	Status   int    `gorm:"column:status"`
	Requests int64  `gorm:"column:requests"`
}

// CFCrawlersHourly serves the last 48 UTC hours of search crawler responses.
func CFCrawlersHourly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := hourlyEndUTC(now, 10)
	from := to.Add(-47 * time.Hour)
	rows, err := selectCrawlerRows(c.DB, "DATE_FORMAT(timeslot, '%Y-%m-%dT%H:00:00Z')", from, to.Add(time.Hour))
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	var timeslots []string
	for t := from; !t.After(to); t = t.Add(time.Hour) {
		timeslots = append(timeslots, t.Format(time.RFC3339))
	}
	payload := buildCrawlerPayload(timeslots, rows)
	payload["partial"] = hourlyPartial(timeslots, now)
	c.JSON(payload)
}

// CFCrawlersDaily serves search crawler responses per UTC date for the last dailyDays dates.
func CFCrawlersDaily(c *serverctx.Context) {
	now := time.Now().UTC()
	to := dailyEndUTC(now)
	from := to.AddDate(0, 0, -(dailyDays - 1))
	rows, err := selectCrawlerRows(c.DB, "DATE_FORMAT(timeslot, '%Y-%m-%d')", from, to.AddDate(0, 0, 1))
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	var timeslots []string
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		timeslots = append(timeslots, d.Format(time.DateOnly))
	}
	payload := buildCrawlerPayload(timeslots, rows)
	payload["partial"] = dailyPartial(timeslots, now, time.UTC)
	c.JSON(payload)
}

func selectCrawlerRows(db *gorm.DB, slotExpr string, from, until time.Time) ([]crawlerSlotRow, error) {
	var rows []crawlerSlotRow
	if !db.Migrator().HasTable("stat_cf_crawler_hourly") {
		return rows, nil
	}
	err := db.Table("stat_cf_crawler_hourly").
		Select(slotExpr+" AS slot, bot, status, SUM(requests) AS requests").
		Where("timeslot >= ? AND timeslot < ?", from.Format(time.DateTime), until.Format(time.DateTime)).
		Group("slot, bot, status").Find(&rows).Error
	return rows, err
}

type crawlerMonthDays struct {
	Month string `gorm:"column:month"`
	Days  int    `gorm:"column:days"`
}

func selectCrawlerDays(db *gorm.DB, from, until time.Time) ([]crawlerMonthDays, error) {
	var rows []crawlerMonthDays
	if !db.Migrator().HasTable("stat_cf_crawler_hourly") {
		return rows, nil
	}
	err := db.Table("stat_cf_crawler_hourly").
		Select("DATE_FORMAT(timeslot, '%Y-%m') AS month, COUNT(DISTINCT DATE(timeslot)) AS days").
		Where("timeslot >= ? AND timeslot < ?", from.Format(time.DateTime), until.Format(time.DateTime)).
		Group("month").Find(&rows).Error
	return rows, err
}

func noteCrawlerCoverage(payload app.H, months []string, observed []crawlerMonthDays, now time.Time) {
	for _, r := range observed {
		idx := slices.Index(months, r.Month)
		if idx < 0 {
			continue
		}
		expected := daysInMonth(r.Month)
		if r.Month == now.UTC().Format(monthLayout) {
			expected = now.UTC().Day()
		}
		if r.Days < expected {
			noteCoverage(payload, "requests", idx, len(months), r.Days)
		}
	}
}

// buildCrawlerPayload gives, per crawler, <bot>_requests and the shares (percent of the slot's
// requests) of refusals (403), rate limits (429), missing pages (404), 503 (mostly what Varnish
// answers over the backend cap) and the other server errors. Slots without requests are null.
func buildCrawlerPayload(timeslots []string, rows []crawlerSlotRow) app.H {
	index := map[string]int{}
	for i, s := range timeslots {
		index[s] = i
	}
	type tally struct{ total, forbidden, limited, notFound, unavailable, failed int64 }
	tallies := map[string][]tally{}
	for _, bot := range crawlerBots {
		tallies[bot] = make([]tally, len(timeslots))
	}
	for _, r := range rows {
		i, ok := index[r.Slot]
		t, known := tallies[r.Bot]
		if !ok || !known {
			continue
		}
		t[i].total += r.Requests
		switch {
		case r.Status == 403:
			t[i].forbidden += r.Requests
		case r.Status == 429:
			t[i].limited += r.Requests
		case r.Status == 404:
			t[i].notFound += r.Requests
		case r.Status == 503:
			t[i].unavailable += r.Requests
		case r.Status >= 500:
			t[i].failed += r.Requests
		}
	}
	var names []string
	for _, bot := range crawlerBots {
		names = append(names, bot+"_requests", bot+"_forbidden_ratio", bot+"_limited_ratio", bot+"_not_found_ratio", bot+"_unavailable_ratio", bot+"_error_ratio")
	}
	series := emptySeriesByNames(names, len(timeslots))
	percent := func(part, total int64) float64 { return float64(int(float64(part)*10000/float64(total)+0.5)) / 100 }
	for _, bot := range crawlerBots {
		for i, t := range tallies[bot] {
			if t.total == 0 {
				continue
			}
			series[bot+"_requests"][i] = t.total
			series[bot+"_forbidden_ratio"][i] = percent(t.forbidden, t.total)
			series[bot+"_limited_ratio"][i] = percent(t.limited, t.total)
			series[bot+"_not_found_ratio"][i] = percent(t.notFound, t.total)
			series[bot+"_unavailable_ratio"][i] = percent(t.unavailable, t.total)
			series[bot+"_error_ratio"][i] = percent(t.failed, t.total)
		}
	}
	resp := mergePayload(timeslots, series, names)
	resp["bots"] = crawlerBots
	return resp
}
