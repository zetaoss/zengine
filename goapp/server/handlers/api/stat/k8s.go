package stat

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/server/serverctx"
	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"
	"github.com/zetaoss/zengine/goapp/tasks/stat/k8s"
)

const k8sStatsTimeout = 5 * time.Second

type storedSeries map[string]map[string]float64

func K8sHourly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := hourlyEndUTC(now, 10)
	slots := timeSlots(to.Add(-47*time.Hour), to, time.Hour)
	payload, err := k8sPayload(c, "1h", slots)
	if err != nil {
		k8sStatError(c, err)
		return
	}
	payload["partial"] = hourlyPartial(slots, now)
	c.JSON(payload)
}

func K8s10m(c *serverctx.Context) {
	to := k8s.TenMinEnd(time.Now().Add(-2 * time.Minute))
	payload, err := k8sPayload(c, "10m", timeSlots(to.Add(-(k8s.TenMinSlots-1)*k8s.TenMinStep), to, k8s.TenMinStep))
	if err != nil {
		k8sStatError(c, err)
		return
	}
	c.JSON(payload)
}

func K8sDaily(c *serverctx.Context) {
	now := time.Now().UTC()
	to := dailyEndUTC(now)
	slots := dateSlots(to.AddDate(0, 0, -(dailyDays-1)), to)
	payload, err := k8sPayload(c, "1d", slots)
	if err != nil {
		k8sStatError(c, err)
		return
	}
	payload["partial"] = dailyPartial(slots, now, time.UTC)
	c.JSON(payload)
}

func k8sStatError(c *serverctx.Context, err error) {
	slog.Error("k8s stats from bob", "err", err)
	statError(c.W)
}

func k8sPayload(c *serverctx.Context, step string, slots []string) (app.H, error) {
	stored, err := fetchStoredSeries(c.R.Context(), c.Config().API.BobEndpoint, step, slots, c.Config().App.DevMode)
	if err != nil {
		return nil, err
	}
	return buildStoredPayload(slots, stored), nil
}

func fetchStoredSeries(ctx context.Context, bobEndpoint, step string, slots []string, devMode bool) (storedSeries, error) {
	ctx, cancel := context.WithTimeout(ctx, k8sStatsTimeout)
	defer cancel()
	var stored storedSeries
	err := bobapi.Get(ctx, bobEndpoint, "/stats/series", url.Values{"step": {step}, "since": {slots[0]}, "until": {slots[len(slots)-1]}}, &stored)
	var status *bobapi.StatusError
	if devMode && errors.As(err, &status) && status.Status == http.StatusNotFound {
		return nil, nil
	}
	return stored, err
}

func buildStoredPayload(slots []string, stored storedSeries) app.H {
	names := slices.Concat(statmodels.StatK8sMetricNames, slices.Collect(maps.Keys(stored)))
	series := emptySeriesByNames(names, len(slots))
	for name, values := range stored {
		for i, slot := range slots {
			if v, ok := values[slot]; ok {
				series[name][i] = v
			}
		}
	}
	return mergePayload(slots, series, names)
}

func timeSlots(from, to time.Time, step time.Duration) []string {
	slots := make([]string, 0, int(to.Sub(from)/step)+1)
	for t := from; !t.After(to); t = t.Add(step) {
		slots = append(slots, t.UTC().Format(time.RFC3339))
	}
	return slots
}
