package stat

import (
	"net/http"
	"slices"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/server/serverctx"

	"gorm.io/gorm"
)

const (
	dailyDays     = 180
	monthlyMonths = 24
	monthLayout   = "2006-01"
)

type monthRule struct {
	fn               func(values []any) any
	annotateCoverage bool
}

func noteCoverage(payload app.H, name string, idx, size, days int) {
	coverage, ok := payload["observed_days"].(map[string][]int)
	if !ok {
		coverage = map[string][]int{}
		payload["observed_days"] = coverage
	}
	if coverage[name] == nil {
		coverage[name] = make([]int, size)
	}
	coverage[name][idx] = days
}

var (
	cfMonthlyDirectMetrics = []string{"uniq_uniques"}
	gaMonthlyDirectMetrics = []string{"active_users", "sessions", "screen_page_views"}

	sumMonthRule     = monthRule{fn: monthSum, annotateCoverage: true}
	meanMonthRule    = monthRule{fn: monthMean}
	medianMonthRule  = monthRule{fn: monthMedian}
	lastMonthRule    = monthRule{fn: monthLast}
	entriesMonthRule = monthRule{fn: monthEntries, annotateCoverage: true}
)

var cfMonthRules = map[string]monthRule{
	"sum_requests":       sumMonthRule,
	"sum_pageViews":      sumMonthRule,
	"sum_bytes":          sumMonthRule,
	"sum_cachedBytes":    sumMonthRule,
	"sum_cachedRequests": sumMonthRule,
	"sum_ipClassMap":     entriesMonthRule,
}

var k8sMonthRules = map[string]monthRule{
	"node_cpu_usage":              meanMonthRule,
	"node_cpu_allocatable":        meanMonthRule,
	"node_memory_usage":           meanMonthRule,
	"node_memory_allocatable":     meanMonthRule,
	"pod_cpu_usage":               meanMonthRule,
	"pod_memory_usage":            meanMonthRule,
	"pvc_storage_usage":           lastMonthRule,
	"pvc_storage_capacity":        lastMonthRule,
	"pod_count":                   meanMonthRule,
	"origin_requests":             sumMonthRule,
	"origin_5xx":                  sumMonthRule,
	"origin_p95_ms":               medianMonthRule,
	"origin_rejected":             sumMonthRule,
	"origin_shed":                 sumMonthRule,
	"cache_hits":                  sumMonthRule,
	"cache_misses":                sumMonthRule,
	"backend_requests":            sumMonthRule,
	"backend_errors":              sumMonthRule,
	"backend_p95_ms":              medianMonthRule,
	"anon_requests":               sumMonthRule,
	"anon_backend_requests":       sumMonthRule,
	"anon_shed":                   sumMonthRule,
	"zengine_generation":          lastMonthRule,
	"varnish_generation":          lastMonthRule,
	"anon_conn_peak":              medianMonthRule,
	"crawler_conn_peak":           medianMonthRule,
	"crawler_requests":            sumMonthRule,
	"crawler_shed":                sumMonthRule,
	"anon_conn_limit":             medianMonthRule,
	"crawler_conn_limit":          medianMonthRule,
	"docker_system_size":          lastMonthRule,
	"redis_persist_memory_used":   meanMonthRule,
	"redis_persist_memory_max":    lastMonthRule,
	"redis_volatile_memory_used":  meanMonthRule,
	"redis_volatile_memory_max":   lastMonthRule,
	"redis_volatile_evicted_keys": sumMonthRule,
	"redis_volatile_hits":         sumMonthRule,
	"redis_volatile_misses":       sumMonthRule,
	"php_cpu_index_get":           meanMonthRule,
	"php_cpu_api_get":             meanMonthRule,
	"php_cpu_edit":                meanMonthRule,
	"php_cpu_api_post":            meanMonthRule,
	"php_cpu_other":               meanMonthRule,
	"php_cpu_actual":              meanMonthRule,
	"php_requests_index_get":      meanMonthRule,
	"php_requests_api_get":        meanMonthRule,
	"php_requests_edit":           meanMonthRule,
	"php_requests_api_post":       meanMonthRule,
	"php_requests_other":          meanMonthRule,
}

var k8sRatioPairs = [][2]string{
	{"anon_shed", "anon_backend_requests"},
	{"crawler_shed", "crawler_requests"},
	{"redis_volatile_hits", "redis_volatile_misses"},
	{"backend_requests", "backend_errors"},
	{"cache_hits", "cache_misses"},
}

func CFMonthly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := dailyEndUTC(now)
	from := firstMonth(to)
	rows, err := selectCFRows(c.DB, []string{"stat_cf_daily"}, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	monthlyRows, err := selectCFMonthlyRows(c.DB, from, to)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	months := monthSlots(from, to)
	partial := monthlyPartial(months, now, time.UTC)
	daily := buildCFDailyPayload(from, to, rows)
	payload := buildMonthlyPayload(daily, cfMonthRules, partial)
	omitUnmatchedMonths(payload, daily, "sum_cachedRequests", "sum_requests")
	omitUnmatchedMonths(payload, daily, "sum_cachedBytes", "sum_bytes")
	mergeCFMonthly(payload, months, monthlyRows)
	c.JSON(payload)
}

func selectCFMonthlyRows(db *gorm.DB, from, to time.Time) ([]statmodels.CFMonthly, error) {
	var rows []statmodels.CFMonthly
	err := db.Table("stat_cf_monthly").
		Where("timeslot >= ? AND timeslot <= ?", from.Format(time.DateOnly), to.Format(time.DateOnly)).
		Order("timeslot ASC").
		Find(&rows).Error
	return rows, err
}

func mergeCFMonthly(payload app.H, months []string, rows []statmodels.CFMonthly) {
	index := make(map[string]int, len(months))
	for i, m := range months {
		index[m] = i
	}
	uniques := make([]any, len(months))
	partial, _ := payload["partial"].([]bool)
	coverage, _ := payload["observed_days"].(map[string][]int)
	for _, r := range rows {
		if len(r.Timeslot) < len(monthLayout) {
			continue
		}
		if idx, ok := index[r.Timeslot[:len(monthLayout)]]; ok {
			if (idx >= len(partial) || !partial[idx]) && !statmodels.MonthCovered(months[idx], r.ThroughDate, r.FetchedAt, time.UTC) {
				continue
			}
			uniques[idx] = float64(r.UniqUniques)
			if r.SumRequests == nil || r.SumPageViews == nil || r.SumBytes == nil || r.SumCachedRequests == nil || r.SumCachedBytes == nil {
				continue
			}
			for name, value := range map[string]*uint64{
				"sum_requests": r.SumRequests, "sum_pageViews": r.SumPageViews, "sum_bytes": r.SumBytes, "sum_cachedRequests": r.SumCachedRequests, "sum_cachedBytes": r.SumCachedBytes,
			} {
				if vals, ok := payload[name].([]any); ok {
					vals[idx] = float64(*value)
				}
				if days := coverage[name]; len(days) > idx {
					days[idx] = 0
				}
			}
		}
	}
	payload["uniq_uniques"] = uniques
}

func CFCrawlersMonthly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := dailyEndUTC(now)
	from := firstMonth(to)
	rows, err := selectCrawlerRows(c.DB, "DATE_FORMAT(timeslot, '%Y-%m')", from, to.AddDate(0, 0, 1))
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	months := monthSlots(from, to)
	days, err := selectCrawlerDays(c.DB, from, to.AddDate(0, 0, 1))
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	payload := buildCrawlerPayload(months, rows)
	payload["partial"] = monthlyPartial(months, now, time.UTC)
	noteCrawlerCoverage(payload, months, days, now)
	c.JSON(payload)
}

func GAMonthly(c *serverctx.Context) {
	gaLoc := statmodels.GAZone
	now := time.Now().In(gaLoc)
	to := dailyEndInLocation(now, gaLoc)
	from := firstMonth(to)
	rows, err := selectGAMonthlyRows(c.DB, from, to)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	months := monthSlots(from, to)
	partial := monthlyPartial(months, now, gaLoc)
	c.JSON(buildGAMonthlyPayload(months, rows, partial))
}

func selectGAMonthlyRows(db *gorm.DB, from, to time.Time) ([]statmodels.GAMonthly, error) {
	var rows []statmodels.GAMonthly
	err := db.Table("stat_ga_monthly").
		Where("timeslot >= ? AND timeslot <= ?", from.Format(time.DateOnly), to.Format(time.DateOnly)).
		Order("timeslot ASC").
		Find(&rows).Error
	return rows, err
}

func buildGAMonthlyPayload(months []string, rows []statmodels.GAMonthly, partial []bool) app.H {
	index := make(map[string]int, len(months))
	for i, m := range months {
		index[m] = i
	}
	series := emptySeriesByNames(statmodels.StatGAMetricNames, len(months))
	for _, r := range rows {
		if len(r.Timeslot) < len(monthLayout) {
			continue
		}
		idx, ok := index[r.Timeslot[:len(monthLayout)]]
		if !ok {
			continue
		}
		if (idx >= len(partial) || !partial[idx]) && !statmodels.MonthCovered(months[idx], r.ThroughDate, r.FetchedAt, statmodels.GAZone) {
			continue
		}
		series["active_users"][idx] = float64(r.ActiveUsers)
		series["sessions"][idx] = float64(r.Sessions)
		series["screen_page_views"][idx] = float64(r.ScreenPageViews)
	}
	payload := mergePayload(months, series, statmodels.StatGAMetricNames)
	payload["partial"] = partial
	return payload
}

func GSCMonthly(c *serverctx.Context) {
	gscLoc, _ := time.LoadLocation("America/Los_Angeles")
	now := time.Now()
	to := dailyEndInLocation(now, gscLoc)
	from := firstMonth(to)
	rows, err := selectNumericRows(c.DB, "stat_gsc_daily", statmodels.StatGSCMetricNames, from, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	months := monthSlots(from, to)
	partial := monthlyPartial(months, now, gscLoc)
	c.JSON(buildGSCMonthlyPayload(months, rows, partial))
}

func GSCIndexMonthly(c *serverctx.Context) {
	gscLoc, _ := time.LoadLocation("America/Los_Angeles")
	now := time.Now()
	to := dailyEndInLocation(now, gscLoc)
	from := firstMonth(to)
	inspections, sitemaps, err := selectGSCIndex(c.DB, from, to)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	months := monthSlots(from, to)
	payload := buildGSCIndexPayload(months, monthLayout, inspections, sitemaps)
	payload["partial"] = monthlyPartial(months, now, gscLoc)
	c.JSON(payload)
}

func MWMonthly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := dailyEndUTC(now)
	from := firstMonth(to)
	prevFrom := from.AddDate(0, -1, 0)
	rows, err := selectNumericRows(c.DB, "stat_mw_daily", statmodels.StatMWMetricNames, prevFrom, to, true)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	rules := map[string]monthRule{}
	for _, name := range statmodels.StatMWMetricNames {
		rules[name] = lastMonthRule
	}
	rules["jobs"] = meanMonthRule
	extMonths := monthSlots(prevFrom, to)
	extPartial := monthlyPartial(extMonths, now, time.UTC)
	ext := buildMonthlyPayload(buildNumericDailyPayload(prevFrom, to, rows, statmodels.StatMWMetricNames, pickMW), rules, extPartial)
	payload, prevValues := trimFirstSlot(ext, statmodels.StatMWMetricNames)
	payload["prev_values"] = prevValues
	c.JSON(payload)
}

func K8sMonthly(c *serverctx.Context) {
	now := time.Now().UTC()
	to := dailyEndUTC(now)
	from := firstMonth(to)
	rows, err := selectK8sDailyRows(c.DB, from, to)
	if err != nil {
		http.Error(c.W, "internal server error", http.StatusInternalServerError)
		return
	}
	partial := monthlyPartial(monthSlots(from, to), now, time.UTC)
	daily := buildK8sDailyPayload(from, to, rows)
	for _, pair := range k8sRatioPairs {
		keepDaysWithBoth(daily, pair[0], pair[1])
	}
	payload := buildMonthlyPayload(daily, k8sMonthRules, partial)
	omitUnmatchedMonths(payload, daily, "origin_shed", "origin_5xx")
	c.JSON(payload)
}

func omitUnmatchedMonths(payload, daily app.H, part, whole string) {
	days, _ := daily["timeslots"].([]string)
	months, _ := payload["timeslots"].([]string)
	partDays, _ := daily[part].([]any)
	wholeDays, _ := daily[whole].([]any)
	totals, _ := payload[part].([]any)
	coverage, _ := payload["observed_days"].(map[string][]int)
	for i, day := range days {
		if (partDays[i] == nil) == (wholeDays[i] == nil) {
			continue
		}
		month := slices.Index(months, day[:len(monthLayout)])
		totals[month] = nil
		if counts := coverage[part]; counts != nil {
			counts[month] = 0
		}
	}
}

func keepDaysWithBoth(daily app.H, a, b string) {
	left, _ := daily[a].([]any)
	right, _ := daily[b].([]any)
	for i := range left {
		if left[i] == nil || right[i] == nil {
			left[i], right[i] = nil, nil
		}
	}
}

func firstMonth(to time.Time) time.Time {
	return time.Date(to.Year(), to.Month()-(monthlyMonths-1), 1, 0, 0, 0, 0, to.Location())
}

func daysInMonth(ym string) int {
	t, err := time.Parse(monthLayout, ym)
	if err != nil {
		return 0
	}
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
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

func buildMonthlyPayload(daily app.H, rules map[string]monthRule, partial []bool) app.H {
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
	expected := make([]int, len(months))
	for i, m := range months {
		expected[i] = daysInMonth(m)
		if i < len(partial) && partial[i] {
			expected[i] = 0
		}
	}
	for _, i := range monthOf {
		if i < len(partial) && partial[i] {
			expected[i]++
		}
	}
	resp := app.H{"timeslots": months}
	if len(partial) == len(months) {
		resp["partial"] = partial
	}
	for name, rule := range rules {
		groups := make([][]any, len(months))
		values, _ := daily[name].([]any)
		for i, v := range values {
			if v != nil {
				groups[monthOf[i]] = append(groups[monthOf[i]], v)
			}
		}
		out := make([]any, len(months))
		for i, g := range groups {
			if len(g) == 0 {
				continue
			}
			if rule.annotateCoverage && len(g) < expected[i] {
				noteCoverage(resp, name, i, len(months), len(g))
			}
			out[i] = rule.fn(g)
		}
		resp[name] = out
	}
	return resp
}

func buildGSCMonthlyPayload(months []string, rows []statmodels.StatNumeric, partial []bool) app.H {
	index := map[string]int{}
	for i, month := range months {
		index[month] = i
	}
	type tally struct {
		days, positionDays                            int
		clicks, impressions, weighted, positionWeight float64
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
		if r.Position != nil || *r.Impressions == 0 {
			tallies[i].positionDays++
		}
		if r.Position != nil {
			tallies[i].positionWeight += *r.Impressions
			tallies[i].weighted += *r.Position * *r.Impressions
		}
	}
	series := emptySeriesByNames(statmodels.StatGSCMetricNames, len(months))
	payload := mergePayload(months, series, statmodels.StatGSCMetricNames)
	for i, t := range tallies {
		if t.days == 0 {
			continue
		}
		isPartial := i < len(partial) && partial[i]
		if !isPartial && t.days < daysInMonth(months[i]) {
			for _, name := range []string{"clicks", "impressions", "ctr"} {
				noteCoverage(payload, name, i, len(months), t.days)
			}
		}
		if !isPartial && t.positionWeight > 0 && t.positionDays < daysInMonth(months[i]) {
			noteCoverage(payload, "position", i, len(months), t.positionDays)
		}
		series["clicks"][i] = t.clicks
		series["impressions"][i] = t.impressions
		if t.impressions > 0 {
			series["ctr"][i] = t.clicks / t.impressions * 100
		}
		if t.positionWeight > 0 {
			series["position"][i] = t.weighted / t.positionWeight
		}
	}
	if len(partial) == len(months) {
		payload["partial"] = partial
	}
	return payload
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
