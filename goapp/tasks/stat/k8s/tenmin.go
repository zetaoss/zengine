package k8s

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"

	"gorm.io/gorm/clause"
)

const (
	// TenMinStep is the slot width of stat_k8s_10m, the source of the 48h tab's k8s charts.
	TenMinStep = 10 * time.Minute
	// TenMinSlots is 48 hours of slots.
	TenMinSlots = 48 * 6
	// tenMinKeep is how long stat_k8s_10m keeps rows; the 48h tab reads only the last TenMinSlots.
	tenMinKeep = 7 * 24 * time.Hour
)

const timeslotLayout = "2006-01-02 15:04:05"

// TenMinEnd is the last 10-minute slot at or before now.
func TenMinEnd(now time.Time) time.Time {
	return now.UTC().Truncate(TenMinStep)
}

// TenMinTask records the k8s metrics of every 10-minute slot of the last 48 hours in stat_k8s_10m.
// Each run fetches only the slots that are missing, newest first, so the first run and a run after
// a pause catch up. Prometheus keeps a few days, so it stops at the first slot with no data
// (node_cpu_allocatable is 0) instead of asking again for every older slot on each run.
type TenMinTask struct{}

func NewTenMinTask() *TenMinTask {
	return &TenMinTask{}
}

func (j *TenMinTask) Execute(ctx context.Context, taskCtx taskctx.Context, _ any) (app.H, error) {
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}
	bobEndpoint := ""
	if cfg := taskCtx.Config(); cfg != nil {
		bobEndpoint = cfg.API.BobEndpoint
	}

	table := db.Table("stat_k8s_10m")
	if err := table.AutoMigrate(&statmodels.K8sHourly{}); err != nil {
		return nil, err
	}

	end := TenMinEnd(time.Now())
	start := end.Add(-(TenMinSlots - 1) * TenMinStep)
	var have []string
	if err := db.Table("stat_k8s_10m").Where("timeslot >= ?", start.Format(timeslotLayout)).Pluck("timeslot", &have).Error; err != nil {
		return nil, err
	}

	fetch := func(at time.Time) (Metrics, error) {
		return FetchMetrics(ctx, bobEndpoint, &at, tenMinMetrics...)
	}
	rows, err := missingTenMinRows(end, have, fetch)
	if len(rows) > 0 {
		if dbErr := db.Table("stat_k8s_10m").Clauses(clause.OnConflict{UpdateAll: true}).Create(&rows).Error; dbErr != nil {
			return nil, dbErr
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to fetch k8s metrics after %d slot(s): %w", len(rows), err)
	}
	var dockerStatus dockerStatusResponse
	if statusErr := bobapi.GetRaw(ctx, bobEndpoint, "/runbox/docker", nil, &dockerStatus); statusErr != nil {
		slog.Warn("fetch Bob Docker system size", "err", statusErr)
	} else if dockerStatus.DockerSystemSize != nil {
		size := float64(*dockerStatus.DockerSystemSize)
		if updateErr := db.Table("stat_k8s_10m").Where("timeslot = ? AND docker_system_size IS NULL", end.Format(timeslotLayout)).Update("docker_system_size", size).Error; updateErr != nil {
			return nil, updateErr
		}
	} else if dockerStatus.DiskUsageError != "" {
		slog.Warn("Bob Docker system size unavailable", "err", dockerStatus.DiskUsageError)
	}

	pruned := db.Table("stat_k8s_10m").Where("timeslot < ?", end.Add(-tenMinKeep).Format(timeslotLayout)).Delete(&statmodels.K8sHourly{})
	if pruned.Error != nil {
		return nil, pruned.Error
	}
	return app.H{"filled": len(rows), "pruned": pruned.RowsAffected}, nil
}

// missingTenMinRows fetches the slots of the TenMinSlots ending at end that are not in have,
// newest first, and stops at the first slot without data or at the first error, returning the
// rows fetched until then.
func missingTenMinRows(end time.Time, have []string, fetch func(time.Time) (Metrics, error)) ([]statmodels.K8sHourly, error) {
	seen := make(map[string]bool, len(have))
	for _, ts := range have {
		if t, err := parseHourlyTimeslot(ts); err == nil {
			seen[t.Format(timeslotLayout)] = true
		}
	}
	var rows []statmodels.K8sHourly
	for i := 0; i < TenMinSlots; i++ {
		at := end.Add(-time.Duration(i) * TenMinStep)
		ts := at.Format(timeslotLayout)
		if seen[ts] {
			continue
		}
		m, err := fetch(at)
		if err != nil {
			return rows, err
		}
		if m.Total("node_cpu_allocatable") == 0 {
			break
		}
		rows = append(rows, rowFromMetrics(ts, m, tenMinSuffix))
	}
	return rows, nil
}
