package gsc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	"github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// inspectPerRun keeps each run short; the worker runs one task at a time.
	inspectPerRun = 10
	inspectGap    = time.Second
)

// InspectTask inspects up to inspectPerRun random articles per run, spread over the Pacific day:
// by any moment the day has its elapsed share of the configured results (GSC_INSPECT_PER_DAY;
// 200 is a tenth of the URL Inspection API's 2,000 a day), so every hour has a similar sample.
// A 429 from Search Console ends the run without an error.
type InspectTask struct {
	now   func() time.Time
	sleep func(context.Context, time.Duration) error
}

func NewInspectTask() *InspectTask {
	return &InspectTask{now: time.Now, sleep: sleepCtx}
}

type samplePage struct {
	PageID       int64
	Title        string
	CanonicalURL string
}

type inspection struct {
	Verdict         string `json:"verdict"`
	CoverageState   string `json:"coverage_state"`
	IndexingState   string `json:"indexing_state"`
	RobotsTxtState  string `json:"robots_txt_state"`
	PageFetchState  string `json:"page_fetch_state"`
	LastCrawlTime   string `json:"last_crawl_time"`
	GoogleCanonical string `json:"google_canonical"`
}

func (j *InspectTask) Execute(ctx context.Context, taskCtx taskctx.Context, _ any) (app.H, error) {
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}
	cfg := taskCtx.Config()
	if cfg.API.GSCInspectPerDay <= 0 {
		return app.H{"disabled": true}, nil
	}
	return j.run(ctx, dbInspections{db}, cfg.API.BobEndpoint, cfg.API.GSCInspectPerDay, func(ctx context.Context, n int) ([]samplePage, error) {
		return randomArticles(ctx, cfg.App.APIServer, n)
	})
}

// inspections stores inspection results.
type inspections interface {
	CountDay(day string) (int64, error)
	Add(row *statmodels.GSCInspection) error
}

type dbInspections struct{ db *gorm.DB }

func (s dbInspections) CountDay(day string) (int64, error) {
	var n int64
	err := s.db.Table("stat_gsc_inspections").Where("day = ?", day).Count(&n).Error
	return n, err
}

func (s dbInspections) Add(row *statmodels.GSCInspection) error {
	return s.db.Table("stat_gsc_inspections").Create(row).Error
}

func (j *InspectTask) run(ctx context.Context, store inspections, bobEndpoint string, perDay int, sample func(context.Context, int) ([]samplePage, error)) (app.H, error) {
	now := j.now().In(pacific)
	day := now.Format(time.DateOnly)
	done, err := store.CountDay(day)
	if err != nil {
		return nil, err
	}
	need := min(inspectPerRun, dueBy(now, perDay)-int(done))
	if need <= 0 {
		return app.H{"day": day, "inspected": 0, "total": done}, nil
	}
	pages, err := sample(ctx, need)
	if err != nil {
		return nil, err
	}
	inspected := 0
	for i, p := range pages {
		if i > 0 {
			if err := j.sleep(ctx, inspectGap); err != nil {
				return nil, err
			}
		}
		var got inspection
		err := bobapi.Get(ctx, bobEndpoint, "/gsc/inspect", url.Values{"url": {p.CanonicalURL}}, &got)
		var statusErr *bobapi.StatusError
		if errors.As(err, &statusErr) && statusErr.Status == http.StatusTooManyRequests {
			slog.Warn("search console inspection quota reached", "day", day, "inspected", inspected)
			return app.H{"day": day, "inspected": inspected, "total": int(done) + inspected, "quota": "exceeded"}, nil
		}
		if err != nil {
			return nil, err
		}
		row := statmodels.GSCInspection{
			Day:             day,
			InspectedAt:     j.now().UTC().Format(time.DateTime),
			PageID:          p.PageID,
			Title:           p.Title,
			URL:             p.CanonicalURL,
			Verdict:         got.Verdict,
			CoverageState:   got.CoverageState,
			IndexingState:   got.IndexingState,
			PageFetchState:  got.PageFetchState,
			RobotsTxtState:  got.RobotsTxtState,
			LastCrawlTime:   dateTimeUTC(got.LastCrawlTime),
			GoogleCanonical: got.GoogleCanonical,
		}
		if err := store.Add(&row); err != nil {
			return nil, err
		}
		inspected++
	}
	return app.H{"day": day, "inspected": inspected, "total": int(done) + inspected}, nil
}

// dueBy is how many of perDay inspections the Pacific day should have by now: its elapsed share,
// rounded up so the day ends complete. Days are 23 or 25 hours at DST changes.
func dueBy(now time.Time, perDay int) int {
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	end := start.AddDate(0, 0, 1)
	due := int(math.Ceil(float64(perDay) * float64(now.Sub(start)) / float64(end.Sub(start))))
	return min(max(due, 1), perDay)
}

// randomArticles asks MediaWiki for n random non-redirect main namespace pages and their
// canonical URLs.
func randomArticles(ctx context.Context, apiServer string, n int) ([]samplePage, error) {
	if apiServer == "" {
		return nil, fmt.Errorf("apiServer is required")
	}
	u, err := url.Parse(apiServer)
	if err != nil {
		return nil, err
	}
	u.Path = "/w/api.php"
	u.RawQuery = url.Values{
		"action": {"query"}, "format": {"json"}, "formatversion": {"2"},
		"generator": {"random"}, "grnnamespace": {"0"}, "grnfilterredir": {"nonredirects"}, "grnlimit": {fmt.Sprint(n)},
		"prop": {"info"}, "inprop": {"url"},
	}.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("mediawiki api failed: %d", resp.StatusCode)
	}
	var payload struct {
		Query struct {
			Pages []struct {
				PageID       int64  `json:"pageid"`
				Title        string `json:"title"`
				CanonicalURL string `json:"canonicalurl"`
			} `json:"pages"`
		} `json:"query"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	pages := make([]samplePage, 0, len(payload.Query.Pages))
	for _, p := range payload.Query.Pages {
		if p.PageID > 0 && p.CanonicalURL != "" {
			pages = append(pages, samplePage{PageID: p.PageID, Title: p.Title, CanonicalURL: p.CanonicalURL})
		}
	}
	return pages, nil
}

// SitemapTask stores the day's latest snapshot of the sitemaps submitted to Search Console.
type SitemapTask struct {
	now func() time.Time
}

func NewSitemapTask() *SitemapTask {
	return &SitemapTask{now: time.Now}
}

type sitemap struct {
	Path           string `json:"path"`
	IsIndex        bool   `json:"is_index"`
	IsPending      bool   `json:"is_pending"`
	LastDownloaded string `json:"last_downloaded"`
	Errors         int64  `json:"errors"`
	Warnings       int64  `json:"warnings"`
	Submitted      int64  `json:"submitted"`
}

func (j *SitemapTask) Execute(ctx context.Context, taskCtx taskctx.Context, _ any) (app.H, error) {
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}
	var got []sitemap
	if err := bobapi.Get(ctx, taskCtx.Config().API.BobEndpoint, "/gsc/sitemaps", nil, &got); err != nil {
		return nil, err
	}
	row := summarizeSitemaps(j.now().In(pacific).Format(time.DateOnly), got)
	err = db.Table("stat_gsc_sitemap_daily").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "timeslot"}},
		DoUpdates: clause.AssignmentColumns([]string{"sitemaps", "submitted", "errors", "warnings", "pending", "last_downloaded"}),
	}).Create(&row).Error
	if err != nil {
		return nil, err
	}
	return app.H{"day": row.Timeslot, "sitemaps": row.Sitemaps, "submitted": row.Submitted}, nil
}

// summarizeSitemaps counts the URL sitemaps (an index's URLs are counted in its children) and
// adds up errors and warnings of all; LastDownloaded is the most recent read of any of them.
func summarizeSitemaps(day string, got []sitemap) statmodels.GSCSitemapDaily {
	row := statmodels.GSCSitemapDaily{Timeslot: day}
	var latest time.Time
	for _, s := range got {
		row.Errors += s.Errors
		row.Warnings += s.Warnings
		if s.IsPending {
			row.Pending++
		}
		if t, err := time.Parse(time.RFC3339, s.LastDownloaded); err == nil && t.After(latest) {
			latest = t
		}
		if s.IsIndex {
			continue
		}
		row.Sitemaps++
		row.Submitted += s.Submitted
	}
	if !latest.IsZero() {
		v := latest.UTC().Format(time.DateTime)
		row.LastDownloaded = &v
	}
	return row
}

// dateTimeUTC turns an RFC3339 time into a UTC DATETIME string, or nil.
func dateTimeUTC(raw string) *string {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil
	}
	v := t.UTC().Format(time.DateTime)
	return &v
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
