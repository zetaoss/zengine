package k8s

import (
	"context"
	"sort"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"

	"gorm.io/gorm/clause"
)

type DailyTask struct{}

func NewDailyTask() *DailyTask {
	return &DailyTask{}
}

type dailyGroup struct {
	nodeCPUUsages            []float64
	nodeCPUAllocs            []float64
	nodeMemUsages            []float64
	nodeMemAllocs            []float64
	podCPUUsages             []float64
	podMemUsages             []float64
	pvcStorages              []float64
	pvcCapacities            []float64
	podCounts                []int
	originReqs               float64
	origin5xx                float64
	originP95s               []float64
	originRejected           float64
	originShed               float64
	cacheHits                float64
	cacheMisses              float64
	backendReqs              float64
	backendErrors            float64
	backendP95s              []float64
	anonReqs                 float64
	anonBackendReqs          *float64
	anonShed                 *float64
	zengineGen               float64
	varnishGen               float64
	anonConnPeak             *float64
	crawlerPeak              *float64
	crawlerReqs              *float64
	crawlerShed              *float64
	anonLimit                *float64
	crawlerLimit             *float64
	dockerSizes              []float64
	redisPersistMemoryUsed   *float64
	redisPersistMemoryMax    *float64
	redisVolatileMemoryUsed  *float64
	redisVolatileMemoryMax   *float64
	redisVolatileEvictedKeys *float64
	redisVolatileHits        *float64
	redisVolatileMisses      *float64
	php                      []statmodels.K8sPHP
}

func (j *DailyTask) Execute(ctx context.Context, taskCtx taskctx.Context, _ any) (app.H, error) {
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}

	since := time.Now().UTC().AddDate(0, 0, -30).Format("2006-01-02 00:00:00")
	var hourlyRows []statmodels.K8sHourly
	if err := db.Table("stat_k8s_hourly").Where("timeslot >= ?", since).Find(&hourlyRows).Error; err != nil {
		return nil, err
	}

	if len(hourlyRows) == 0 {
		return app.H{"rows": 0}, nil
	}

	rows := aggregateDaily(hourlyRows)

	if err := db.Table("stat_k8s_daily").AutoMigrate(&statmodels.K8sDaily{}); err != nil {
		return nil, err
	}

	if len(rows) > 0 {
		if err := db.Table("stat_k8s_daily").Clauses(clause.OnConflict{
			UpdateAll: true,
		}).Create(&rows).Error; err != nil {
			return nil, err
		}
	}

	return app.H{"rows": len(rows)}, nil
}

func aggregateDaily(hourlyRows []statmodels.K8sHourly) []statmodels.K8sDaily {
	grouped := make(map[string]*dailyGroup)

	for _, h := range hourlyRows {
		if len(h.Timeslot) < 10 {
			continue
		}
		date := h.Timeslot[:10]
		g, exists := grouped[date]
		if !exists {
			g = &dailyGroup{}
			grouped[date] = g
		}
		g.nodeCPUUsages = append(g.nodeCPUUsages, h.NodeCPUUsage)
		g.nodeCPUAllocs = append(g.nodeCPUAllocs, h.NodeCPUAllocatable)
		g.nodeMemUsages = append(g.nodeMemUsages, h.NodeMemoryUsage)
		g.nodeMemAllocs = append(g.nodeMemAllocs, h.NodeMemoryAllocatable)
		g.podCPUUsages = append(g.podCPUUsages, h.PodCPUUsage)
		g.podMemUsages = append(g.podMemUsages, h.PodMemoryUsage)
		// Rows collected before PVC storage tracking was introduced contain the
		// column's zero value. Exclude those missing historical samples.
		if h.PVCStorageUsage > 0 {
			g.pvcStorages = append(g.pvcStorages, h.PVCStorageUsage)
		}
		if h.PVCStorageCapacity > 0 {
			g.pvcCapacities = append(g.pvcCapacities, h.PVCStorageCapacity)
		}
		g.podCounts = append(g.podCounts, h.PodCount)
		if h.DockerSystemSize != nil {
			g.dockerSizes = append(g.dockerSizes, *h.DockerSystemSize)
		}
		g.zengineGen = max(g.zengineGen, h.ZengineGeneration)
		// Limits are config snapshots; the day keeps its highest, like the peaks they are drawn with.
		g.anonLimit = maxMeasured(g.anonLimit, h.AnonConnLimit)
		g.crawlerLimit = maxMeasured(g.crawlerLimit, h.CrawlerConnLimit)
		g.varnishGen = max(g.varnishGen, h.VarnishGeneration)
		g.redisPersistMemoryUsed = maxMeasured(g.redisPersistMemoryUsed, h.RedisPersistMemoryUsed)
		g.redisPersistMemoryMax = maxMeasured(g.redisPersistMemoryMax, h.RedisPersistMemoryMax)
		g.redisVolatileMemoryUsed = maxMeasured(g.redisVolatileMemoryUsed, h.RedisVolatileMemoryUsed)
		g.redisVolatileMemoryMax = maxMeasured(g.redisVolatileMemoryMax, h.RedisVolatileMemoryMax)
	}

	// Origin values cover the hour before their timeslot, so they belong to that hour's day.
	// Only days with snapshot rows get them: a day of origin values alone would be written with zeros.
	for _, h := range hourlyRows {
		g, ok := grouped[intervalDate(h.Timeslot)]
		if !ok {
			continue
		}
		g.originReqs += h.OriginRequests
		g.origin5xx += h.Origin5xx
		g.originRejected += h.OriginRejected
		g.originShed += h.OriginShed
		g.cacheHits += h.CacheHits
		g.cacheMisses += h.CacheMisses
		g.backendReqs += h.BackendRequests
		g.backendErrors += h.BackendErrors
		g.anonReqs += h.AnonRequests
		g.anonBackendReqs = addMeasured(g.anonBackendReqs, h.AnonBackendRequests)
		g.anonShed = addMeasured(g.anonShed, h.AnonShed)
		g.anonConnPeak = maxMeasured(g.anonConnPeak, h.AnonConnPeak)
		g.crawlerPeak = maxMeasured(g.crawlerPeak, h.CrawlerConnPeak)
		g.crawlerReqs = addMeasured(g.crawlerReqs, h.CrawlerRequests)
		g.crawlerShed = addMeasured(g.crawlerShed, h.CrawlerShed)
		g.redisVolatileEvictedKeys = addMeasured(g.redisVolatileEvictedKeys, h.RedisVolatileEvictedKeys)
		g.redisVolatileHits = addMeasured(g.redisVolatileHits, h.RedisVolatileHits)
		g.redisVolatileMisses = addMeasured(g.redisVolatileMisses, h.RedisVolatileMisses)
		g.php = append(g.php, h.K8sPHP)
		// 0 means the hour has no backend latency (not measured yet, or no fetches).
		if h.BackendP95Ms > 0 {
			g.backendP95s = append(g.backendP95s, h.BackendP95Ms)
		}
		// Hours without origin traffic or collected before origin tracking have no p95.
		if h.OriginRequests > 0 {
			g.originP95s = append(g.originP95s, h.OriginP95Ms)
		}
	}

	dates := make([]string, 0, len(grouped))
	for date := range grouped {
		dates = append(dates, date)
	}
	sort.Strings(dates)

	rows := make([]statmodels.K8sDaily, 0, len(dates))
	for _, date := range dates {
		g := grouped[date]
		d := statmodels.K8sDaily{
			Timeslot:                 date,
			NodeCPUUsage:             medianFloat64(g.nodeCPUUsages),
			NodeCPUAllocatable:       medianFloat64(g.nodeCPUAllocs),
			NodeMemoryUsage:          medianFloat64(g.nodeMemUsages),
			NodeMemoryAllocatable:    medianFloat64(g.nodeMemAllocs),
			PodCPUUsage:              medianFloat64(g.podCPUUsages),
			PodMemoryUsage:           medianFloat64(g.podMemUsages),
			PVCStorageUsage:          medianFloat64(g.pvcStorages),
			PVCStorageCapacity:       medianFloat64(g.pvcCapacities),
			PodCount:                 medianInt(g.podCounts),
			OriginRequests:           g.originReqs,
			Origin5xx:                g.origin5xx,
			OriginP95Ms:              medianFloat64(g.originP95s),
			OriginRejected:           g.originRejected,
			OriginShed:               g.originShed,
			CacheHits:                g.cacheHits,
			CacheMisses:              g.cacheMisses,
			BackendRequests:          g.backendReqs,
			BackendErrors:            g.backendErrors,
			BackendP95Ms:             medianFloat64(g.backendP95s),
			AnonRequests:             g.anonReqs,
			AnonBackendRequests:      g.anonBackendReqs,
			AnonShed:                 g.anonShed,
			ZengineGeneration:        g.zengineGen,
			VarnishGeneration:        g.varnishGen,
			AnonConnPeak:             g.anonConnPeak,
			CrawlerConnPeak:          g.crawlerPeak,
			CrawlerRequests:          g.crawlerReqs,
			CrawlerShed:              g.crawlerShed,
			AnonConnLimit:            g.anonLimit,
			CrawlerConnLimit:         g.crawlerLimit,
			DockerSystemSize:         medianPointer(g.dockerSizes),
			RedisPersistMemoryUsed:   g.redisPersistMemoryUsed,
			RedisPersistMemoryMax:    g.redisPersistMemoryMax,
			RedisVolatileMemoryUsed:  g.redisVolatileMemoryUsed,
			RedisVolatileMemoryMax:   g.redisVolatileMemoryMax,
			RedisVolatileEvictedKeys: g.redisVolatileEvictedKeys,
			RedisVolatileHits:        g.redisVolatileHits,
			RedisVolatileMisses:      g.redisVolatileMisses,
			K8sPHP:                   meanPHP(g.php),
		}
		rows = append(rows, d)
	}
	return rows
}

// intervalDate is the date of the hour that ends at timeslot.
// maxMeasured and addMeasured combine hourly values, keeping nil (not collected) when no hour has one.
func maxMeasured(acc, v *float64) *float64 {
	if v == nil {
		return acc
	}
	if acc == nil || *v > *acc {
		x := *v
		return &x
	}
	return acc
}

func addMeasured(acc, v *float64) *float64 {
	if v == nil {
		return acc
	}
	x := *v
	if acc != nil {
		x += *acc
	}
	return &x
}

func intervalDate(timeslot string) string {
	t, err := parseHourlyTimeslot(timeslot)
	if err != nil {
		return ""
	}
	return t.Add(-time.Hour).Format("2006-01-02")
}

func medianFloat64(vals []float64) float64 {
	n := len(vals)
	if n == 0 {
		return 0
	}
	sorted := make([]float64, n)
	copy(sorted, vals)
	sort.Float64s(sorted)

	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[(n-1)/2] + sorted[n/2]) / 2.0
}

func medianPointer(vals []float64) *float64 {
	if len(vals) == 0 {
		return nil
	}
	median := medianFloat64(vals)
	return &median
}

func medianInt(vals []int) int {
	n := len(vals)
	if n == 0 {
		return 0
	}
	sorted := make([]int, n)
	copy(sorted, vals)
	sort.Ints(sorted)

	if n%2 == 1 {
		return sorted[n/2]
	}
	return int((float64(sorted[(n-1)/2])+float64(sorted[n/2]))/2.0 + 0.5)
}
