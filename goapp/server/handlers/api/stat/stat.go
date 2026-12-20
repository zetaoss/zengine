package stat

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/server/serverctx"
	"github.com/zetaoss/zengine/goapp/tasks/stat/k8s"

	"gorm.io/gorm"
)

func parseDays(r *http.Request) (int, bool) {
	days, err := strconv.Atoi(r.PathValue("days"))
	if err != nil || days != 240 {
		return 0, false
	}
	return days, true
}

func CFHourly(c *serverctx.Context) {
	to := hourlyEndUTC(time.Now().UTC(), 10)
	from := to.Add(-47 * time.Hour)
	rows, err := selectCFRows(c.DB, []string{"stat_cf_hourly"}, from, to, false)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildCFHourlyPayload(from, to, rows))
}

func CFDaily(c *serverctx.Context) {
	days, ok := parseDays(c.R)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}
	to := dailyEndUTC(time.Now().UTC())
	from := to.AddDate(0, 0, -(days - 1))
	rows, err := selectCFRows(c.DB, []string{"stat_cf_daily"}, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildCFDailyPayload(from, to, rows))
}

func GAHourly(c *serverctx.Context) {
	to := hourlyEndUTC(time.Now().UTC(), 10)
	from := to.Add(-47 * time.Hour)
	rows, err := selectNumericRows(c.DB, "stat_ga_hourly", []string{"active_users", "screen_page_views", "sessions"}, from, to, false)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildNumericHourlyPayload(from, to, rows, statmodels.StatGAMetricNames, func(row statmodels.StatNumeric, name string) *float64 {
		switch name {
		case "active_users":
			return row.ActiveUsers
		case "screen_page_views":
			return row.ScreenPageViews
		case "sessions":
			return row.Sessions
		default:
			return nil
		}
	}))
}

func GADaily(c *serverctx.Context) {
	days, ok := parseDays(c.R)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}
	// GA dates are in the property's time zone, so the range ends at the latest stored date.
	to := dailyEndUTC(time.Now().UTC())
	var latest sql.NullTime
	if err := c.DB.Raw("SELECT MAX(timeslot) FROM stat_ga_daily").Scan(&latest).Error; err == nil && latest.Valid {
		to = dailyEndUTC(latest.Time)
	}
	from := to.AddDate(0, 0, -(days - 1))
	rows, err := selectNumericRows(c.DB, "stat_ga_daily", []string{"active_users", "screen_page_views", "sessions"}, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildNumericDailyPayload(from, to, rows, statmodels.StatGAMetricNames, func(row statmodels.StatNumeric, name string) *float64 {
		switch name {
		case "active_users":
			return row.ActiveUsers
		case "screen_page_views":
			return row.ScreenPageViews
		case "sessions":
			return row.Sessions
		default:
			return nil
		}
	}))
}

func GSCHourly(c *serverctx.Context) {
	to := hourlyEndUTC(time.Now().UTC(), 10)
	from := to.Add(-47 * time.Hour)
	rows, err := selectNumericRows(c.DB, "stat_gsc_hourly", []string{"clicks", "impressions", "ctr", "position"}, from, to, false)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildNumericHourlyPayload(from, to, rows, statmodels.StatGSCMetricNames, func(row statmodels.StatNumeric, name string) *float64 {
		switch name {
		case "clicks":
			return row.Clicks
		case "impressions":
			return row.Impressions
		case "ctr":
			return row.Ctr
		case "position":
			return row.Position
		default:
			return nil
		}
	}))
}

func GSCDaily(c *serverctx.Context) {
	days, ok := parseDays(c.R)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}
	gscLoc, _ := time.LoadLocation("America/Los_Angeles")
	to := dailyEndInLocation(time.Now(), gscLoc)
	from := to.AddDate(0, 0, -(days - 1))
	rows, err := selectNumericRows(c.DB, "stat_gsc_daily", []string{"clicks", "impressions", "ctr", "position"}, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildNumericDailyPayload(from, to, rows, statmodels.StatGSCMetricNames, func(row statmodels.StatNumeric, name string) *float64 {
		switch name {
		case "clicks":
			return row.Clicks
		case "impressions":
			return row.Impressions
		case "ctr":
			return row.Ctr
		case "position":
			return row.Position
		default:
			return nil
		}
	}))
}

func MWHourly(c *serverctx.Context) {
	to := hourlyEndUTC(time.Now().UTC(), 10)
	from := to.Add(-47 * time.Hour)
	rows, err := selectNumericRows(c.DB, "stat_mw_hourly", []string{"pages", "articles", "edits", "images", "users", "activeusers", "admins", "jobs", "main_pages", "main_lt300", "main_lt600"}, from, to, false)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildNumericHourlyPayload(from, to, rows, statmodels.StatMWMetricNames, func(row statmodels.StatNumeric, name string) *float64 {
		switch name {
		case "pages":
			return row.Pages
		case "articles":
			return row.Articles
		case "edits":
			return row.Edits
		case "images":
			return row.Images
		case "users":
			return row.Users
		case "activeusers":
			return row.ActiveUsersMW
		case "admins":
			return row.Admins
		case "jobs":
			return row.Jobs
		case "main_pages":
			return row.MainPages
		case "main_lt300":
			return row.MainLt300
		case "main_lt600":
			return row.MainLt600
		default:
			return nil
		}
	}))
}

func MWDaily(c *serverctx.Context) {
	days, ok := parseDays(c.R)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}
	to := dailyEndUTC(time.Now().UTC())
	from := to.AddDate(0, 0, -(days - 1))
	rows, err := selectNumericRows(c.DB, "stat_mw_daily", []string{"pages", "articles", "edits", "images", "users", "activeusers", "admins", "jobs", "main_pages", "main_lt300", "main_lt600"}, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildNumericDailyPayload(from, to, rows, statmodels.StatMWMetricNames, func(row statmodels.StatNumeric, name string) *float64 {
		switch name {
		case "pages":
			return row.Pages
		case "articles":
			return row.Articles
		case "edits":
			return row.Edits
		case "images":
			return row.Images
		case "users":
			return row.Users
		case "activeusers":
			return row.ActiveUsersMW
		case "admins":
			return row.Admins
		case "jobs":
			return row.Jobs
		case "main_pages":
			return row.MainPages
		case "main_lt300":
			return row.MainLt300
		case "main_lt600":
			return row.MainLt600
		default:
			return nil
		}
	}))
}

func K8sHourly(c *serverctx.Context) {
	to := hourlyEndUTC(time.Now().UTC(), 10)
	from := to.Add(-47 * time.Hour)
	var rows []statmodels.K8sHourly
	if c.DB.Migrator().HasTable("stat_k8s_hourly") {
		if err := c.DB.Table("stat_k8s_hourly").Where("timeslot >= ? AND timeslot <= ?", from.Format("2006-01-02 15:04:05"), to.Format("2006-01-02 15:04:05")).Order("timeslot ASC").Find(&rows).Error; err != nil {
			http.Error(c.W, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	c.JSON(buildK8sPayload(from, to, time.Hour, rows))
}

// K8s10m is the last 48 hours of stat_k8s_10m. The newest slot shows from 2 minutes past it,
// after stat-k8s-10m has run.
func K8s10m(c *serverctx.Context) {
	to := k8s.TenMinEnd(time.Now().Add(-2 * time.Minute))
	from := to.Add(-(k8s.TenMinSlots - 1) * k8s.TenMinStep)
	var rows []statmodels.K8sHourly
	if c.DB.Migrator().HasTable("stat_k8s_10m") {
		if err := c.DB.Table("stat_k8s_10m").Where("timeslot >= ? AND timeslot <= ?", from.Format("2006-01-02 15:04:05"), to.Format("2006-01-02 15:04:05")).Order("timeslot ASC").Find(&rows).Error; err != nil {
			http.Error(c.W, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	c.JSON(buildK8sPayload(from, to, k8s.TenMinStep, rows))
}

func K8sDaily(c *serverctx.Context) {
	days, ok := parseDays(c.R)
	if !ok {
		http.NotFound(c.W, c.R)
		return
	}
	to := dailyEndUTC(time.Now().UTC())
	from := to.AddDate(0, 0, -(days - 1))
	var rows []statmodels.K8sDaily
	if c.DB.Migrator().HasTable("stat_k8s_daily") {
		if err := c.DB.Table("stat_k8s_daily").Where("timeslot >= ? AND timeslot <= ?", from.Format("2006-01-02"), to.Format("2006-01-02")).Order("timeslot ASC").Find(&rows).Error; err != nil {
			http.Error(c.W, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	c.JSON(buildK8sDailyPayload(from, to, rows))
}

func buildK8sPayload(from time.Time, to time.Time, step time.Duration, rows []statmodels.K8sHourly) app.H {
	timeslots := make([]string, 0, int(to.Sub(from)/step)+1)
	indexByTimeslot := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.Add(step) {
		k := cursor.UTC().Format(time.RFC3339)
		indexByTimeslot[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(statmodels.StatK8sMetricNames, len(timeslots))
	rowMap := map[string]statmodels.K8sHourly{}
	for _, r := range rows {
		tsStr := r.Timeslot
		var t time.Time
		var err error
		if t, err = time.Parse(time.RFC3339, tsStr); err != nil {
			if t, err = time.Parse("2006-01-02 15:04:05", tsStr); err != nil {
				t, err = time.Parse("2006-01-02T15:04:05", tsStr)
			}
		}
		if err == nil {
			rowMap[t.UTC().Format(time.RFC3339)] = r
		}
	}

	for timeslot, idx := range indexByTimeslot {
		if r, ok := rowMap[timeslot]; ok {
			series["node_cpu_usage"][idx] = r.NodeCPUUsage
			series["node_cpu_allocatable"][idx] = r.NodeCPUAllocatable
			series["node_memory_usage"][idx] = r.NodeMemoryUsage
			series["node_memory_allocatable"][idx] = r.NodeMemoryAllocatable
			series["pod_cpu_usage"][idx] = r.PodCPUUsage
			series["pod_memory_usage"][idx] = r.PodMemoryUsage
			if r.PVCStorageCapacity > 0 {
				series["pvc_storage_usage"][idx] = r.PVCStorageUsage
				series["pvc_storage_capacity"][idx] = r.PVCStorageCapacity
			}
			series["pod_count"][idx] = float64(r.PodCount)
			if r.OriginRequests > 0 {
				series["origin_requests"][idx] = r.OriginRequests
				series["origin_5xx"][idx] = r.Origin5xx
				series["origin_p95_ms"][idx] = r.OriginP95Ms
				series["origin_rejected"][idx] = r.OriginRejected
			}
			// Varnish counters were collected later than the ingress ones; earlier rows have zeros.
			if r.CacheHits+r.CacheMisses > 0 {
				series["origin_shed"][idx] = r.OriginShed
				series["cache_hits"][idx] = r.CacheHits
				series["cache_misses"][idx] = r.CacheMisses
				series["backend_requests"][idx] = r.BackendRequests
				series["backend_errors"][idx] = r.BackendErrors
				series["anon_requests"][idx] = r.AnonRequests
				setMeasured(series, idx, "anon_backend_requests", r.AnonBackendRequests)
				setMeasured(series, idx, "anon_shed", r.AnonShed)
				// The backend latency histogram was collected later than the counters; 0 means not measured.
				if r.BackendP95Ms > 0 {
					series["backend_p95_ms"][idx] = r.BackendP95Ms
				}
			}
			// Deployment generations were collected later; 0 means not measured. The page marks a change where it rises.
			if r.ZengineGeneration > 0 {
				series["zengine_generation"][idx] = r.ZengineGeneration
			}
			if r.VarnishGeneration > 0 {
				series["varnish_generation"][idx] = r.VarnishGeneration
			}
			// Collected later than the other Varnish values; nil means not collected.
			setMeasured(series, idx, "anon_conn_peak", r.AnonConnPeak)
			setMeasured(series, idx, "crawler_conn_peak", r.CrawlerConnPeak)
			setMeasured(series, idx, "crawler_requests", r.CrawlerRequests)
			setMeasured(series, idx, "crawler_shed", r.CrawlerShed)
			setMeasured(series, idx, "anon_conn_limit", r.AnonConnLimit)
			setMeasured(series, idx, "crawler_conn_limit", r.CrawlerConnLimit)
			setMeasured(series, idx, "docker_system_size", r.DockerSystemSize)
			setMeasured(series, idx, "redis_persist_memory_used", r.RedisPersistMemoryUsed)
			setMeasured(series, idx, "redis_persist_memory_max", r.RedisPersistMemoryMax)
			setMeasured(series, idx, "redis_volatile_memory_used", r.RedisVolatileMemoryUsed)
			setMeasured(series, idx, "redis_volatile_memory_max", r.RedisVolatileMemoryMax)
			setMeasured(series, idx, "redis_volatile_evicted_keys", r.RedisVolatileEvictedKeys)
			setMeasured(series, idx, "redis_volatile_hits", r.RedisVolatileHits)
			setMeasured(series, idx, "redis_volatile_misses", r.RedisVolatileMisses)
			for name, v := range r.ByName() {
				setMeasured(series, idx, name, *v)
			}
		}
	}
	return mergePayload(timeslots, series, statmodels.StatK8sMetricNames)
}

func buildK8sDailyPayload(from time.Time, to time.Time, rows []statmodels.K8sDaily) app.H {
	timeslots := make([]string, 0, 90)
	indexByDate := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.AddDate(0, 0, 1) {
		k := cursor.Format("2006-01-02")
		indexByDate[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(statmodels.StatK8sMetricNames, len(timeslots))
	rowMap := map[string]statmodels.K8sDaily{}
	for _, r := range rows {
		rowMap[r.Timeslot] = r
	}

	for dateKey, idx := range indexByDate {
		if r, ok := rowMap[dateKey]; ok {
			series["node_cpu_usage"][idx] = r.NodeCPUUsage
			series["node_cpu_allocatable"][idx] = r.NodeCPUAllocatable
			series["node_memory_usage"][idx] = r.NodeMemoryUsage
			series["node_memory_allocatable"][idx] = r.NodeMemoryAllocatable
			series["pod_cpu_usage"][idx] = r.PodCPUUsage
			series["pod_memory_usage"][idx] = r.PodMemoryUsage
			if r.PVCStorageCapacity > 0 {
				series["pvc_storage_usage"][idx] = r.PVCStorageUsage
				series["pvc_storage_capacity"][idx] = r.PVCStorageCapacity
			}
			series["pod_count"][idx] = float64(r.PodCount)
			if r.OriginRequests > 0 {
				series["origin_requests"][idx] = r.OriginRequests
				series["origin_5xx"][idx] = r.Origin5xx
				series["origin_p95_ms"][idx] = r.OriginP95Ms
				series["origin_rejected"][idx] = r.OriginRejected
			}
			// Varnish counters were collected later than the ingress ones; earlier rows have zeros.
			if r.CacheHits+r.CacheMisses > 0 {
				series["origin_shed"][idx] = r.OriginShed
				series["cache_hits"][idx] = r.CacheHits
				series["cache_misses"][idx] = r.CacheMisses
				series["backend_requests"][idx] = r.BackendRequests
				series["backend_errors"][idx] = r.BackendErrors
				series["anon_requests"][idx] = r.AnonRequests
				setMeasured(series, idx, "anon_backend_requests", r.AnonBackendRequests)
				setMeasured(series, idx, "anon_shed", r.AnonShed)
				// The backend latency histogram was collected later than the counters; 0 means not measured.
				if r.BackendP95Ms > 0 {
					series["backend_p95_ms"][idx] = r.BackendP95Ms
				}
			}
			// Deployment generations were collected later; 0 means not measured. The page marks a change where it rises.
			if r.ZengineGeneration > 0 {
				series["zengine_generation"][idx] = r.ZengineGeneration
			}
			if r.VarnishGeneration > 0 {
				series["varnish_generation"][idx] = r.VarnishGeneration
			}
			// Collected later than the other Varnish values; nil means not collected.
			setMeasured(series, idx, "anon_conn_peak", r.AnonConnPeak)
			setMeasured(series, idx, "crawler_conn_peak", r.CrawlerConnPeak)
			setMeasured(series, idx, "crawler_requests", r.CrawlerRequests)
			setMeasured(series, idx, "crawler_shed", r.CrawlerShed)
			setMeasured(series, idx, "anon_conn_limit", r.AnonConnLimit)
			setMeasured(series, idx, "crawler_conn_limit", r.CrawlerConnLimit)
			setMeasured(series, idx, "docker_system_size", r.DockerSystemSize)
			setMeasured(series, idx, "redis_persist_memory_used", r.RedisPersistMemoryUsed)
			setMeasured(series, idx, "redis_persist_memory_max", r.RedisPersistMemoryMax)
			setMeasured(series, idx, "redis_volatile_memory_used", r.RedisVolatileMemoryUsed)
			setMeasured(series, idx, "redis_volatile_memory_max", r.RedisVolatileMemoryMax)
			setMeasured(series, idx, "redis_volatile_evicted_keys", r.RedisVolatileEvictedKeys)
			setMeasured(series, idx, "redis_volatile_hits", r.RedisVolatileHits)
			setMeasured(series, idx, "redis_volatile_misses", r.RedisVolatileMisses)
			for name, v := range r.ByName() {
				setMeasured(series, idx, name, *v)
			}
		}
	}
	return mergePayload(timeslots, series, statmodels.StatK8sMetricNames)
}

func selectCFRows(db *gorm.DB, tables []string, from time.Time, to time.Time, dateOnly bool) ([]statmodels.StatCF, error) {
	merged := map[string]statmodels.StatCF{}
	for _, table := range tables {
		if !db.Migrator().HasTable(table) {
			continue
		}
		rows := make([]statmodels.StatCF, 0, 512)
		q := db.Table(table).Select("timeslot", "name", "value").Where("name IN ?", statmodels.StatCFMetricNames)
		if dateOnly {
			q = q.Where("DATE(timeslot) >= ?", from.Format("2006-01-02")).Where("DATE(timeslot) <= ?", to.Format("2006-01-02"))
		} else {
			q = q.Where("timeslot BETWEEN ? AND ?", from.Format("2006-01-02 15:04:05"), to.Format("2006-01-02 15:04:05"))
		}
		if err := q.Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, row := range rows {
			merged[row.Timeslot.Format("2006-01-02 15:04:05")+"-"+row.Name] = row
		}
	}
	out := make([]statmodels.StatCF, 0, len(merged))
	for _, row := range merged {
		out = append(out, row)
	}
	return out, nil
}

func selectNumericRows(db *gorm.DB, table string, columns []string, from time.Time, to time.Time, dateOnly bool) ([]statmodels.StatNumeric, error) {
	if !db.Migrator().HasTable(table) {
		return nil, nil
	}
	selectCols := append([]string{"timeslot"}, columns...)
	rows := make([]statmodels.StatNumeric, 0, 256)
	q := db.Table(table).Select(selectCols).Order("timeslot")
	if dateOnly {
		q = q.Where("DATE(timeslot) >= ?", from.Format("2006-01-02")).Where("DATE(timeslot) <= ?", to.Format("2006-01-02"))
	} else {
		q = q.Where("timeslot BETWEEN ? AND ?", from.Format("2006-01-02 15:04:05"), to.Format("2006-01-02 15:04:05"))
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func buildCFHourlyPayload(from time.Time, to time.Time, rows []statmodels.StatCF) app.H {
	timeslots := make([]string, 0, 48)
	indexByTimeslot := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.Add(time.Hour) {
		k := cursor.UTC().Format(time.RFC3339)
		indexByTimeslot[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(statmodels.StatCFMetricNames, len(timeslots))
	for _, row := range rows {
		timeslot := row.Timeslot.UTC().Format(time.RFC3339)
		idx, ok := indexByTimeslot[timeslot]
		if !ok {
			continue
		}
		values, ok := series[row.Name]
		if !ok {
			continue
		}
		values[idx] = parseJSONValue(row.Value)
		series[row.Name] = values
	}
	return mergePayload(timeslots, series, statmodels.StatCFMetricNames)
}

func buildCFDailyPayload(from time.Time, to time.Time, rows []statmodels.StatCF) app.H {
	timeslots := make([]string, 0, 90)
	indexByDate := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.AddDate(0, 0, 1) {
		k := cursor.Format("2006-01-02")
		indexByDate[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(statmodels.StatCFMetricNames, len(timeslots))
	for _, row := range rows {
		dateKey := row.Timeslot.Format("2006-01-02")
		idx, ok := indexByDate[dateKey]
		if !ok {
			continue
		}
		values, ok := series[row.Name]
		if !ok {
			continue
		}
		values[idx] = parseJSONValue(row.Value)
		series[row.Name] = values
	}
	return mergePayload(timeslots, series, statmodels.StatCFMetricNames)
}

func buildNumericHourlyPayload(from time.Time, to time.Time, rows []statmodels.StatNumeric, names []string, pick func(statmodels.StatNumeric, string) *float64) app.H {
	timeslots := make([]string, 0, 48)
	indexByTimeslot := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.Add(time.Hour) {
		k := cursor.UTC().Format(time.RFC3339)
		indexByTimeslot[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(names, len(timeslots))
	for _, row := range rows {
		timeslot := row.Timeslot.UTC().Format(time.RFC3339)
		idx, ok := indexByTimeslot[timeslot]
		if !ok {
			continue
		}
		for _, name := range names {
			if v := pick(row, name); v != nil {
				series[name][idx] = *v
			}
		}
	}
	return mergePayload(timeslots, series, names)
}

func buildNumericDailyPayload(from time.Time, to time.Time, rows []statmodels.StatNumeric, names []string, pick func(statmodels.StatNumeric, string) *float64) app.H {
	timeslots := make([]string, 0, 90)
	indexByDate := map[string]int{}
	for cursor := from; !cursor.After(to); cursor = cursor.AddDate(0, 0, 1) {
		k := cursor.Format("2006-01-02")
		indexByDate[k] = len(timeslots)
		timeslots = append(timeslots, k)
	}
	series := emptySeriesByNames(names, len(timeslots))
	for _, row := range rows {
		dateKey := row.Timeslot.Format("2006-01-02")
		idx, ok := indexByDate[dateKey]
		if !ok {
			continue
		}
		for _, name := range names {
			if v := pick(row, name); v != nil {
				series[name][idx] = *v
			}
		}
	}
	return mergePayload(timeslots, series, names)
}

func setMeasured(series map[string][]any, idx int, name string, v *float64) {
	if v != nil {
		series[name][idx] = *v
	}
}

func emptySeriesByNames(names []string, size int) map[string][]any {
	series := map[string][]any{}
	for _, name := range names {
		series[name] = make([]any, size)
	}
	return series
}

func mergePayload(timeslots []string, series map[string][]any, orderedNames []string) app.H {
	resp := app.H{"timeslots": timeslots}
	for _, name := range orderedNames {
		resp[name] = series[name]
	}
	return resp
}

func parseJSONValue(raw string) any {
	if raw == "" {
		return nil
	}
	var out any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

func hourlyEndUTC(now time.Time, readyMinute int) time.Time {
	current := now.UTC()
	end := time.Date(current.Year(), current.Month(), current.Day(), current.Hour(), 0, 0, 0, time.UTC)
	if current.Minute() < readyMinute {
		end = end.Add(-time.Hour)
	}
	return end
}

func dailyEndUTC(now time.Time) time.Time {
	current := now.UTC()
	return time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, time.UTC)
}

func dailyEndInLocation(now time.Time, loc *time.Location) time.Time {
	current := now.In(loc)
	return time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, loc)
}
