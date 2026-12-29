package scheduler

import (
	"testing"
	"time"

	"github.com/robfig/cron/v3"

	"github.com/zetaoss/zengine/goapp/worker/registry"
)

func TestMonthlyStatsRefreshFifteenMinutesAfterProviderMonthCloses(t *testing.T) {
	t.Parallel()

	seoul, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		t.Fatal(err)
	}
	reg := registry.New()
	for taskType, providerZone := range map[string]*time.Location{
		"stat-cf-monthly": time.UTC,
		"stat-ga-monthly": seoul,
	} {
		spec, ok := reg.FindSpec(taskType)
		if !ok {
			t.Fatalf("%s is not registered", taskType)
		}
		schedule, err := cron.ParseStandard(spec.Cron)
		if err != nil {
			t.Fatal(err)
		}
		monthClose := time.Date(2027, 1, 1, 0, 0, 0, 0, providerZone)
		firstRun := schedule.Next(monthClose.In(cronLocation()))
		if delay := firstRun.Sub(monthClose); delay != 15*time.Minute {
			t.Errorf("%s first runs %s after its month closes, want 15m", taskType, delay)
		}
		runs := 0
		for run := firstRun; run.Before(monthClose.AddDate(0, 0, 1)); run = schedule.Next(run) {
			runs++
		}
		if runs != 4 {
			t.Errorf("%s runs %d times a day, want 4", taskType, runs)
		}
	}
}
