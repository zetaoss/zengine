package cf

import (
	"context"
	"net/url"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"
	"github.com/zetaoss/zengine/goapp/tasks/stat/timeutil"

	"gorm.io/gorm/clause"
)

// crawlerBackfill is how far back the first run reads; Cloudflare keeps the data about 31 days.
const crawlerBackfill = 30 * 24 * time.Hour

// CrawlerCount is one hour's requests from one verified search engine crawler with one edge status.
type CrawlerCount struct {
	Timeslot string `json:"timeslot"`
	Bot      string `json:"bot"`
	Status   int    `json:"status"`
	Requests int64  `json:"requests"`
}

type crawlerRow struct {
	Timeslot string `gorm:"column:timeslot"`
	Bot      string `gorm:"column:bot"`
	Status   int    `gorm:"column:status"`
	Requests int64  `gorm:"column:requests"`
}

// CrawlerTask stores the last 48 hours of search crawler responses (30 days when the table is empty).
type CrawlerTask struct{}

func NewCrawlerTask() *CrawlerTask {
	return &CrawlerTask{}
}

func (j *CrawlerTask) Execute(ctx context.Context, taskCtx taskctx.Context, _ any) (app.H, error) {
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}

	until := timeutil.HourlyEndUTC(time.Now().UTC(), 10).Add(time.Hour)
	since := until.Add(-48 * time.Hour)
	var stored int64
	if err := db.Table("stat_cf_crawler_hourly").Count(&stored).Error; err != nil {
		return nil, err
	}
	if stored == 0 {
		since = until.Add(-crawlerBackfill)
	}

	var counts []CrawlerCount
	params := url.Values{"since": {since.Format(time.RFC3339)}, "until": {until.Format(time.RFC3339)}}
	if err := bobapi.Get(ctx, taskCtx.Config().API.BobEndpoint, "/cloudflare/crawlers", params, &counts); err != nil {
		return nil, err
	}

	rows := make([]crawlerRow, 0, len(counts))
	for _, c := range counts {
		t, err := time.Parse(time.RFC3339, c.Timeslot)
		if err != nil {
			continue
		}
		rows = append(rows, crawlerRow{Timeslot: t.UTC().Format(time.DateTime), Bot: c.Bot, Status: c.Status, Requests: c.Requests})
	}
	if len(rows) > 0 {
		err := db.Table("stat_cf_crawler_hourly").Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "timeslot"}, {Name: "bot"}, {Name: "status"}},
			DoUpdates: clause.AssignmentColumns([]string{"requests"}),
		}).CreateInBatches(&rows, 1000).Error
		if err != nil {
			return nil, err
		}
	}
	return app.H{"rows": len(rows), "since": since.Format(time.RFC3339)}, nil
}
