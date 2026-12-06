package stat

import (
	"net/http"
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
	to := hourlyEndUTC(time.Now().UTC(), 10)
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
	c.JSON(buildCrawlerPayload(timeslots, rows))
}

// CFCrawlersDaily serves search crawler responses per UTC date for the last {days} dates.
func CFCrawlersDaily(c *serverctx.Context) {
	days, ok := parseDays(c.R)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}
	to := dailyEndUTC(time.Now().UTC())
	from := to.AddDate(0, 0, -(days - 1))
	rows, err := selectCrawlerRows(c.DB, "DATE_FORMAT(timeslot, '%Y-%m-%d')", from, to.AddDate(0, 0, 1))
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	var timeslots []string
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		timeslots = append(timeslots, d.Format(time.DateOnly))
	}
	c.JSON(buildCrawlerPayload(timeslots, rows))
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

// buildCrawlerPayload gives, per crawler, <bot>_requests and the shares (percent of the slot's
// requests) of refusals (403, 429), missing pages (404) and server errors (5xx, including the
// 503 Varnish answers over the backend cap). Slots without requests are null.
func buildCrawlerPayload(timeslots []string, rows []crawlerSlotRow) app.H {
	index := map[string]int{}
	for i, s := range timeslots {
		index[s] = i
	}
	type tally struct{ total, refused, notFound, failed int64 }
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
		case r.Status == 403 || r.Status == 429:
			t[i].refused += r.Requests
		case r.Status == 404:
			t[i].notFound += r.Requests
		case r.Status >= 500:
			t[i].failed += r.Requests
		}
	}
	var names []string
	for _, bot := range crawlerBots {
		names = append(names, bot+"_requests", bot+"_refused_ratio", bot+"_not_found_ratio", bot+"_error_ratio")
	}
	series := emptySeriesByNames(names, len(timeslots))
	percent := func(part, total int64) float64 { return float64(int(float64(part)*10000/float64(total)+0.5)) / 100 }
	for _, bot := range crawlerBots {
		for i, t := range tallies[bot] {
			if t.total == 0 {
				continue
			}
			series[bot+"_requests"][i] = t.total
			series[bot+"_refused_ratio"][i] = percent(t.refused, t.total)
			series[bot+"_not_found_ratio"][i] = percent(t.notFound, t.total)
			series[bot+"_error_ratio"][i] = percent(t.failed, t.total)
		}
	}
	resp := mergePayload(timeslots, series, names)
	resp["bots"] = crawlerBots
	return resp
}
