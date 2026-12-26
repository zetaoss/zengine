package stat

import (
	"net/http"
	"slices"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/server/serverctx"
)

const (
	dailyDays     = 180
	monthlyMonths = 24
	monthLayout   = "2006-01"
)

type monthRule func(values []any) any

var cfMonthRules = map[string]monthRule{
	"uniq_uniques":       monthMean,
	"sum_requests":       monthSum,
	"sum_pageViews":      monthSum,
	"sum_bytes":          monthSum,
	"sum_cachedBytes":    monthSum,
	"sum_cachedRequests": monthSum,
	"sum_ipClassMap":     monthEntries,
}

var gaMonthRules = map[string]monthRule{
	"active_users":      monthMean,
	"screen_page_views": monthSum,
	"sessions":          monthSum,
}

var k8sMonthRules = map[string]monthRule{
	"node_cpu_usage":              monthMean,
	"node_cpu_allocatable":        monthMean,
	"node_memory_usage":           monthMean,
	"node_memory_allocatable":     monthMean,
	"pod_cpu_usage":               monthMean,
	"pod_memory_usage":            monthMean,
	"pvc_storage_usage":           monthLast,
	"pvc_storage_capacity":        monthLast,
	"pod_count":                   monthMean,
	"origin_requests":             monthSum,
	"origin_5xx":                  monthSum,
	"origin_p95_ms":               monthMedian,
	"origin_rejected":             monthSum,
	"origin_shed":                 monthSum,
	"cache_hits":                  monthSum,
	"cache_misses":                monthSum,
	"backend_requests":            monthSum,
	"backend_errors":              monthSum,
	"backend_p95_ms":              monthMedian,
	"anon_requests":               monthSum,
	"anon_backend_requests":       monthSum,
	"anon_shed":                   monthSum,
	"zengine_generation":          monthLast,
	"varnish_generation":          monthLast,
	"anon_conn_peak":              monthMedian,
	"crawler_conn_peak":           monthMedian,
	"crawler_requests":            monthSum,
	"crawler_shed":                monthSum,
	"anon_conn_limit":             monthMedian,
	"crawler_conn_limit":          monthMedian,
	"docker_system_size":          monthLast,
	"redis_persist_memory_used":   monthMean,
	"redis_persist_memory_max":    monthLast,
	"redis_volatile_memory_used":  monthMean,
	"redis_volatile_memory_max":   monthLast,
	"redis_volatile_evicted_keys": monthSum,
	"redis_volatile_hits":         monthSum,
	"redis_volatile_misses":       monthSum,
	"php_cpu_index_get":           monthMean,
	"php_cpu_api_get":             monthMean,
	"php_cpu_edit":                monthMean,
	"php_cpu_api_post":            monthMean,
	"php_cpu_other":               monthMean,
	"php_cpu_actual":              monthMean,
	"php_requests_index_get":      monthMean,
	"php_requests_api_get":        monthMean,
	"php_requests_edit":           monthMean,
	"php_requests_api_post":       monthMean,
	"php_requests_other":          monthMean,
}

func CFMonthly(c *serverctx.Context) {
	to := dailyEndUTC(time.Now().UTC())
	from := firstMonth(to)
	rows, err := selectCFRows(c.DB, []string{"stat_cf_daily"}, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildMonthlyPayload(buildCFDailyPayload(from, to, rows), cfMonthRules))
}

func CFCrawlersMonthly(c *serverctx.Context) {
	to := dailyEndUTC(time.Now().UTC())
	from := firstMonth(to)
	rows, err := selectCrawlerRows(c.DB, "DATE_FORMAT(timeslot, '%Y-%m')", from, to.AddDate(0, 0, 1))
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildCrawlerPayload(monthSlots(from, to), rows))
}

func GAMonthly(c *serverctx.Context) {
	to := gaDailyEnd(c.DB)
	from := firstMonth(to)
	rows, err := selectNumericRows(c.DB, "stat_ga_daily", statmodels.StatGAMetricNames, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildMonthlyPayload(buildNumericDailyPayload(from, to, rows, statmodels.StatGAMetricNames, pickGA), gaMonthRules))
}

func GSCMonthly(c *serverctx.Context) {
	gscLoc, _ := time.LoadLocation("America/Los_Angeles")
	to := dailyEndInLocation(time.Now(), gscLoc)
	from := firstMonth(to)
	rows, err := selectNumericRows(c.DB, "stat_gsc_daily", statmodels.StatGSCMetricNames, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildGSCMonthlyPayload(monthSlots(from, to), rows))
}

func GSCIndexMonthly(c *serverctx.Context) {
	gscLoc, _ := time.LoadLocation("America/Los_Angeles")
	to := dailyEndInLocation(time.Now(), gscLoc)
	from := firstMonth(to)
	inspections, sitemaps, err := selectGSCIndex(c.DB, from, to)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildGSCIndexPayload(monthSlots(from, to), monthLayout, inspections, sitemaps))
}

func MWMonthly(c *serverctx.Context) {
	to := dailyEndUTC(time.Now().UTC())
	from := firstMonth(to)
	rows, err := selectNumericRows(c.DB, "stat_mw_daily", statmodels.StatMWMetricNames, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	rules := map[string]monthRule{}
	for _, name := range statmodels.StatMWMetricNames {
		rules[name] = monthLast
	}
	rules["jobs"] = monthMean
	c.JSON(buildMonthlyPayload(buildNumericDailyPayload(from, to, rows, statmodels.StatMWMetricNames, pickMW), rules))
}

func K8sMonthly(c *serverctx.Context) {
	to := dailyEndUTC(time.Now().UTC())
	from := firstMonth(to)
	rows, err := selectK8sDailyRows(c.DB, from, to)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	c.JSON(buildMonthlyPayload(buildK8sDailyPayload(from, to, rows), k8sMonthRules))
}

func firstMonth(to time.Time) time.Time {
	return time.Date(to.Year(), to.Month()-(monthlyMonths-1), 1, 0, 0, 0, 0, to.Location())
}

func dateSlots(from, to time.Time) []string {
	slots := []string{}
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		slots = append(slots, d.Format(time.DateOnly))
	}
	return slots
}

func monthSlots(from, to time.Time) []string {
	slots := []string{}
	for m := from; !m.After(to); m = m.AddDate(0, 1, 0) {
		slots = append(slots, m.Format(monthLayout))
	}
	return slots
}

func buildMonthlyPayload(daily app.H, rules map[string]monthRule) app.H {
	days, _ := daily["timeslots"].([]string)
	months := []string{}
	monthOf := make([]int, len(days))
	for i, day := range days {
		month := day[:len(monthLayout)]
		if len(months) == 0 || months[len(months)-1] != month {
			months = append(months, month)
		}
		monthOf[i] = len(months) - 1
	}
	resp := app.H{"timeslots": months}
	for name, rule := range rules {
		byMonth := make([][]any, len(months))
		values, _ := daily[name].([]any)
		for i, v := range values {
			if v != nil {
				byMonth[monthOf[i]] = append(byMonth[monthOf[i]], v)
			}
		}
		out := make([]any, len(months))
		for i, group := range byMonth {
			if len(group) > 0 {
				out[i] = rule(group)
			}
		}
		resp[name] = out
	}
	return resp
}

func buildGSCMonthlyPayload(months []string, rows []statmodels.StatNumeric) app.H {
	index := map[string]int{}
	for i, month := range months {
		index[month] = i
	}
	type tally struct {
		days                          int
		clicks, impressions, weighted float64
	}
	tallies := make([]tally, len(months))
	for _, r := range rows {
		i, ok := index[r.Timeslot.Format(monthLayout)]
		if !ok || r.Clicks == nil || r.Impressions == nil {
			continue
		}
		tallies[i].days++
		tallies[i].clicks += *r.Clicks
		tallies[i].impressions += *r.Impressions
		if r.Position != nil {
			tallies[i].weighted += *r.Position * *r.Impressions
		}
	}
	series := emptySeriesByNames(statmodels.StatGSCMetricNames, len(months))
	for i, t := range tallies {
		if t.days == 0 {
			continue
		}
		series["clicks"][i] = t.clicks
		series["impressions"][i] = t.impressions
		if t.impressions > 0 {
			series["ctr"][i] = t.clicks / t.impressions * 100
			series["position"][i] = t.weighted / t.impressions
		}
	}
	return mergePayload(months, series, statmodels.StatGSCMetricNames)
}

func monthNumbers(values []any) []float64 {
	numbers := make([]float64, 0, len(values))
	for _, v := range values {
		if n, ok := v.(float64); ok {
			numbers = append(numbers, n)
		}
	}
	return numbers
}

func monthSum(values []any) any {
	numbers := monthNumbers(values)
	if len(numbers) == 0 {
		return nil
	}
	total := 0.0
	for _, n := range numbers {
		total += n
	}
	return total
}

func monthMean(values []any) any {
	numbers := monthNumbers(values)
	if len(numbers) == 0 {
		return nil
	}
	return monthSum(values).(float64) / float64(len(numbers))
}

func monthMedian(values []any) any {
	numbers := monthNumbers(values)
	if len(numbers) == 0 {
		return nil
	}
	slices.Sort(numbers)
	mid := len(numbers) / 2
	if len(numbers)%2 == 1 {
		return numbers[mid]
	}
	return (numbers[mid-1] + numbers[mid]) / 2
}

func monthLast(values []any) any {
	return values[len(values)-1]
}

func monthEntries(values []any) any {
	totals := map[string]float64{}
	keys := []string{}
	for _, v := range values {
		entries, _ := v.([]any)
		for _, e := range entries {
			entry, _ := e.(map[string]any)
			key, isKey := entry["key"].(string)
			requests, isCount := entry["requests"].(float64)
			if !isKey || !isCount {
				continue
			}
			if _, seen := totals[key]; !seen {
				keys = append(keys, key)
			}
			totals[key] += requests
		}
	}
	merged := make([]any, 0, len(keys))
	for _, key := range keys {
		merged = append(merged, map[string]any{"key": key, "requests": totals[key]})
	}
	return merged
}
