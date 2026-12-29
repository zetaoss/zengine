package ga

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"

	"gorm.io/gorm/clause"
)

const gaMonthlyBackfillStart = "2024-01"

type MonthlyInput struct {
	Since string `json:"since"`
	Until string `json:"until"`
}

type MonthlyTask struct{}

func NewMonthlyTask() *MonthlyTask {
	return &MonthlyTask{}
}

func (j *MonthlyTask) Execute(ctx context.Context, taskCtx taskctx.Context, input MonthlyInput) (app.H, error) {
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	var count int64
	if input.Since == "" || input.Until == "" {
		if err := db.Table("stat_ga_monthly").Count(&count).Error; err != nil {
			return nil, err
		}
	}
	since, until, err := resolveGAMonthRange(now, count, input)
	if err != nil {
		return nil, err
	}
	rows, err := reportMonthly(ctx, taskCtx.Config().API.BobEndpoint, since, until, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if len(rows) > 0 {
		if err := db.Table("stat_ga_monthly").Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "timeslot"}},
			DoUpdates: clause.AssignmentColumns([]string{"active_users", "sessions", "screen_page_views", "through_date", "fetched_at"}),
		}).Create(&rows).Error; err != nil {
			return nil, err
		}
	}
	return app.H{"rows": len(rows), "since": since, "until": until}, nil
}

func resolveGAMonthRange(now time.Time, existingCount int64, input MonthlyInput) (string, string, error) {
	if input.Since != "" || input.Until != "" {
		if input.Since == "" || input.Until == "" {
			return "", "", fmt.Errorf("both since and until are required (YYYY-MM)")
		}
		s, err := time.Parse("2006-01", input.Since)
		if err != nil || len(input.Since) != 7 {
			return "", "", fmt.Errorf("invalid since month %q", input.Since)
		}
		u, err := time.Parse("2006-01", input.Until)
		if err != nil || len(input.Until) != 7 || u.Before(s) {
			return "", "", fmt.Errorf("invalid until month %q", input.Until)
		}
		return input.Since, input.Until, nil
	}
	// Use a +14h margin so the range includes the current month in any GA property time zone.
	local := now.UTC().Add(14 * time.Hour)
	cur := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, time.UTC)
	if existingCount == 0 {
		return gaMonthlyBackfillStart, cur.Format("2006-01"), nil
	}
	return cur.AddDate(0, -1, 0).Format("2006-01"), cur.Format("2006-01"), nil
}

// reportMonthly fetches GA4 monthly totals using pointer fields so missing metrics fail
// instead of silently becoming 0.
func reportMonthly(ctx context.Context, bobEndpoint, since, until string, fetchedAt time.Time) ([]statmodels.GAMonthly, error) {
	var raw []struct {
		Timeslot        string  `json:"timeslot"`
		Sessions        *uint64 `json:"sessions"`
		ScreenPageViews *uint64 `json:"screen_page_views"`
		ActiveUsers     *uint64 `json:"active_users"`
		ThroughDate     string  `json:"through_date"`
	}
	params := url.Values{"interval": {"month"}, "since": {since}, "until": {until}}
	if err := bobapi.Get(ctx, bobEndpoint, "/ga/report", params, &raw); err != nil {
		return nil, err
	}
	out := make([]statmodels.GAMonthly, 0, len(raw))
	stamp := fetchedAt.UTC().Truncate(time.Second)
	for _, r := range raw {
		if len(r.Timeslot) != 7 {
			return nil, fmt.Errorf("ga monthly: invalid timeslot %q", r.Timeslot)
		}
		if _, err := time.Parse("2006-01", r.Timeslot); err != nil {
			return nil, fmt.Errorf("ga monthly: invalid timeslot %q: %w", r.Timeslot, err)
		}
		if _, err := time.Parse(time.DateOnly, r.ThroughDate); err != nil {
			return nil, fmt.Errorf("ga monthly: invalid through_date %q for %s", r.ThroughDate, r.Timeslot)
		}
		if r.ActiveUsers == nil || r.Sessions == nil || r.ScreenPageViews == nil {
			return nil, fmt.Errorf("ga monthly: missing required metric for %s", r.Timeslot)
		}
		out = append(out, statmodels.GAMonthly{
			Timeslot:        r.Timeslot + "-01",
			ActiveUsers:     *r.ActiveUsers,
			Sessions:        *r.Sessions,
			ScreenPageViews: *r.ScreenPageViews,
			ThroughDate:     r.ThroughDate,
			FetchedAt:       stamp,
		})
	}
	return out, nil
}
