package cf

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"
)

const cfMonthlyBackfillMonths = 12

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
	automatic := input.Since == "" && input.Until == ""
	since, until, err := resolveCFMonthRange(now, input)
	if err != nil {
		return nil, err
	}
	complete := map[string]bool{}
	if automatic {
		var existing []statmodels.CFMonthly
		if err := db.Table("stat_cf_monthly").Where("timeslot >= ?", since.Format(time.DateOnly)).Find(&existing).Error; err != nil {
			return nil, err
		}
		for _, r := range existing {
			ym := r.Timeslot[:7]
			complete[ym] = r.SumRequests != nil && r.SumPageViews != nil && r.SumBytes != nil && r.SumCachedRequests != nil && r.SumCachedBytes != nil && statmodels.MonthCovered(ym, r.ThroughDate, r.FetchedAt, time.UTC)
		}
	}
	bobEndpoint := taskCtx.Config().API.BobEndpoint
	saved := 0
	var errs []string
	for m := since; !m.After(until); m = m.AddDate(0, 1, 0) {
		ym := m.Format("2006-01")
		if complete[ym] && m.Before(until.AddDate(0, -1, 0)) {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		started := time.Now().UTC()
		groups, fetchErr := FetchAnalytics(ctx, bobEndpoint, "month", ym, ym)
		if bobapi.NotServed(fetchErr) {
			return nil, fetchErr
		}
		if fetchErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", ym, fetchErr))
			continue
		}
		row, ok, parseErr := parseCFMonthlyGroup(ym, groups, started)
		if parseErr != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", ym, parseErr))
			continue
		}
		if !ok {
			continue
		}
		if saveErr := db.Table("stat_cf_monthly").Clauses(statmodels.MonthlyConflict("uniq_uniques", "sum_requests", "sum_page_views", "sum_bytes", "sum_cached_requests", "sum_cached_bytes")).Create(&row).Error; saveErr != nil {
			errs = append(errs, fmt.Sprintf("%s: save: %v", ym, saveErr))
			continue
		}
		saved++
	}
	if len(errs) > 0 {
		return app.H{"saved": saved, "errors": errs}, fmt.Errorf("stat-cf-monthly failed for %d month(s): %s", len(errs), strings.Join(errs, "; "))
	}
	return app.H{"saved": saved, "since": since.Format("2006-01"), "until": until.Format("2006-01")}, nil
}

func resolveCFMonthRange(now time.Time, input MonthlyInput) (time.Time, time.Time, error) {
	if input.Since != "" || input.Until != "" {
		if input.Since == "" || input.Until == "" {
			return time.Time{}, time.Time{}, fmt.Errorf("both since and until are required (YYYY-MM)")
		}
		s, err := time.Parse("2006-01", input.Since)
		if err != nil || len(input.Since) != 7 {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid since month %q", input.Since)
		}
		u, err := time.Parse("2006-01", input.Until)
		if err != nil || len(input.Until) != 7 || u.Before(s) {
			return time.Time{}, time.Time{}, fmt.Errorf("invalid until month %q", input.Until)
		}
		return s, u, nil
	}
	cur := time.Date(now.UTC().Year(), now.UTC().Month(), 1, 0, 0, 0, 0, time.UTC)
	return cur.AddDate(0, -(cfMonthlyBackfillMonths - 1), 0), cur, nil
}

func parseCFMonthlyGroup(ym string, groups []Group, fetchedAt time.Time) (statmodels.CFMonthly, bool, error) {
	if len(groups) == 0 {
		return statmodels.CFMonthly{}, false, nil
	}
	if len(groups) > 1 {
		return statmodels.CFMonthly{}, false, fmt.Errorf("expected at most 1 row, got %d", len(groups))
	}
	g := groups[0]
	if g.Timeslot != ym {
		return statmodels.CFMonthly{}, false, fmt.Errorf("unexpected timeslot %q, want %q", g.Timeslot, ym)
	}
	if !statmodels.ValidMonthRange(ym, g.ThroughDate, fetchedAt.UTC()) {
		return statmodels.CFMonthly{}, false, fmt.Errorf("invalid through_date %q", g.ThroughDate)
	}
	raw, exists := g.Metrics["uniq_uniques"]
	if !exists || raw == "" {
		return statmodels.CFMonthly{}, false, fmt.Errorf("missing uniq_uniques")
	}
	val, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return statmodels.CFMonthly{}, false, fmt.Errorf("invalid uniq_uniques %q: %w", raw, err)
	}
	row := statmodels.CFMonthly{
		Timeslot:    ym + "-01",
		UniqUniques: val,
		ThroughDate: g.ThroughDate,
		FetchedAt:   fetchedAt.UTC().Truncate(time.Second),
	}
	for key, target := range map[string]**uint64{"sum_requests": &row.SumRequests, "sum_pageViews": &row.SumPageViews, "sum_bytes": &row.SumBytes, "sum_cachedRequests": &row.SumCachedRequests, "sum_cachedBytes": &row.SumCachedBytes} {
		v, err := strconv.ParseUint(g.Metrics[key], 10, 64)
		if err != nil {
			return statmodels.CFMonthly{}, false, fmt.Errorf("invalid %s: %w", key, err)
		}
		*target = &v
	}
	return row, true, nil
}
