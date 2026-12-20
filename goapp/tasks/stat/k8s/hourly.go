package k8s

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"sort"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"
	"github.com/zetaoss/zengine/goapp/tasks/stat/timeutil"

	"gorm.io/gorm/clause"
)

type NodeMetric struct {
	Name              string
	CPUUsage          float64
	CPUAllocatable    float64
	MemoryUsage       float64
	MemoryAllocatable float64
}

type PodMetric struct {
	Name        string
	Namespace   string
	CPUUsage    float64
	MemoryUsage float64
}

type PVCMetric struct {
	Name         string
	Namespace    string
	Usage        float64
	Capacity     float64
	UsagePercent float64
}

// Sample is one series of a bob metric.
type Sample struct {
	Labels map[string]string `json:"labels"`
	Value  float64           `json:"value"`
}

// Metrics is bob's /metrics/ result. Metric names match the stat_k8s_hourly columns; the PromQL
// behind them (node pool, namespace, PVC) is configured in bob.
type Metrics map[string][]Sample

type dockerStatusResponse struct {
	DockerSystemSize *int64 `json:"docker_system_size"`
	DiskUsageError   string `json:"disk_usage_error"`
}

// FetchMetrics gets the named metrics (all when names is empty) from bob at the given time
// (nil: now). bob answers 404 when a name is not configured.
func FetchMetrics(ctx context.Context, bobEndpoint string, at *time.Time, names ...string) (Metrics, error) {
	params := url.Values{}
	if len(names) > 0 {
		params["name"] = names
	}
	if at != nil {
		params.Set("time", at.UTC().Format(time.RFC3339))
	}
	var m Metrics
	err := bobapi.Get(ctx, bobEndpoint, "/metrics/", params, &m)
	return m, err
}

// Total sums every series of a metric.
func (m Metrics) Total(name string) float64 {
	var total float64
	for _, s := range m[name] {
		total += s.Value
	}
	return total
}

// Measured is the metric's total, or nil when bob returned no series for it (not collected yet).
func (m Metrics) Measured(name string) *float64 {
	if len(m[name]) == 0 {
		return nil
	}
	total := m.Total(name)
	return &total
}

// byLabels groups a metric's values by the given label values.
func (m Metrics) byLabels(name string, labels ...string) map[[2]string]float64 {
	out := map[[2]string]float64{}
	for _, s := range m[name] {
		var key [2]string
		for i, l := range labels {
			key[i] = s.Labels[l]
		}
		out[key] += s.Value
	}
	return out
}

// Nodes returns per-node values (label node), sorted by name.
func (m Metrics) Nodes() []NodeMetric {
	nodes := map[string]*NodeMetric{}
	set := func(metric string, apply func(*NodeMetric, float64)) {
		for key, v := range m.byLabels(metric, "node") {
			n, ok := nodes[key[0]]
			if !ok {
				n = &NodeMetric{Name: key[0]}
				nodes[key[0]] = n
			}
			apply(n, v)
		}
	}
	set("node_cpu_usage", func(n *NodeMetric, v float64) { n.CPUUsage = v })
	set("node_cpu_allocatable", func(n *NodeMetric, v float64) { n.CPUAllocatable = v })
	set("node_memory_usage", func(n *NodeMetric, v float64) { n.MemoryUsage = v })
	set("node_memory_allocatable", func(n *NodeMetric, v float64) { n.MemoryAllocatable = v })

	out := make([]NodeMetric, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, *n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Pods returns per-pod values (labels namespace, pod), sorted by name.
func (m Metrics) Pods() []PodMetric {
	pods := map[[2]string]*PodMetric{}
	set := func(metric string, apply func(*PodMetric, float64)) {
		for key, v := range m.byLabels(metric, "namespace", "pod") {
			p, ok := pods[key]
			if !ok {
				p = &PodMetric{Namespace: key[0], Name: key[1]}
				pods[key] = p
			}
			apply(p, v)
		}
	}
	set("pod_cpu_usage", func(p *PodMetric, v float64) { p.CPUUsage = v })
	set("pod_memory_usage", func(p *PodMetric, v float64) { p.MemoryUsage = v })

	out := make([]PodMetric, 0, len(pods))
	for _, p := range pods {
		out = append(out, *p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// PVCs returns per-PVC values (labels namespace, persistentvolumeclaim).
func (m Metrics) PVCs() []PVCMetric {
	capacity := m.byLabels("pvc_storage_capacity", "namespace", "persistentvolumeclaim")
	out := []PVCMetric{}
	for key, used := range m.byLabels("pvc_storage_usage", "namespace", "persistentvolumeclaim") {
		pvc := PVCMetric{Namespace: key[0], Name: key[1], Usage: used, Capacity: capacity[key]}
		if pvc.Capacity > 0 {
			pvc.UsagePercent = pvc.Usage / pvc.Capacity * 100
		}
		out = append(out, pvc)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Namespace+out[i].Name < out[j].Namespace+out[j].Name })
	return out
}

// baseMetrics are the columns shared by stat_k8s_hourly and stat_k8s_10m, requested from bob by name.
var baseMetrics = []string{
	"node_cpu_usage", "node_cpu_allocatable", "node_memory_usage", "node_memory_allocatable",
	"pod_cpu_usage", "pod_memory_usage", "pod_count",
	"pvc_storage_usage", "pvc_storage_capacity",
	"origin_requests", "origin_5xx", "origin_p95_ms",
	"origin_rejected", "origin_shed", "cache_hits", "cache_misses",
	"backend_requests", "backend_errors", "backend_p95_ms", "anon_requests",
	"anon_backend_requests", "anon_shed",
	"zengine_generation", "varnish_generation",
	"anon_conn_peak", "crawler_conn_peak", "crawler_requests", "crawler_shed",
	"anon_conn_limit", "crawler_conn_limit",
	"redis_persist_memory_used", "redis_persist_memory_max",
	"redis_volatile_memory_used", "redis_volatile_memory_max",
	"redis_volatile_evicted_keys", "redis_volatile_hits", "redis_volatile_misses",
}

var (
	hourlyMetrics = withPHPMetrics("")
	tenMinMetrics = withPHPMetrics(tenMinSuffix)
)

type HourlyTask struct{}

func NewHourlyTask() *HourlyTask {
	return &HourlyTask{}
}

type HourlyTaskPayload struct {
	Timeslot string `json:"timeslot"`
}

func (a *HourlyTask) Decode(raw []byte) (any, error) {
	var input HourlyTaskPayload
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &input); err != nil {
			return nil, err
		}
	}
	return input, nil
}

func (j *HourlyTask) Execute(ctx context.Context, taskCtx taskctx.Context, input HourlyTaskPayload) (app.H, error) {
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}

	bobEndpoint := ""
	if cfg := taskCtx.Config(); cfg != nil {
		bobEndpoint = cfg.API.BobEndpoint
	}

	ts := input.Timeslot
	if ts == "" {
		ts = timeutil.HourlyEndUTC(time.Now().UTC(), 0).Format("2006-01-02 15:04:05")
	}
	evaluationTime, err := parseHourlyTimeslot(ts)
	if err != nil {
		return nil, fmt.Errorf("invalid timeslot %q: %w", ts, err)
	}
	liveSlot := timeutil.HourlyEndUTC(time.Now().UTC(), 0)

	m, err := FetchMetrics(ctx, bobEndpoint, &evaluationTime, hourlyMetrics...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch k8s metrics: %w", err)
	}

	row := rowFromMetrics(ts, m, "")

	if err := db.Table("stat_k8s_hourly").AutoMigrate(&statmodels.K8sHourly{}); err != nil {
		return nil, err
	}
	if evaluationTime.Equal(liveSlot) {
		var dockerStatus dockerStatusResponse
		if err := bobapi.GetRaw(ctx, bobEndpoint, "/runbox/docker", nil, &dockerStatus); err != nil {
			slog.Warn("fetch Bob Docker system size", "err", err)
		} else if dockerStatus.DockerSystemSize != nil {
			size := float64(*dockerStatus.DockerSystemSize)
			row.DockerSystemSize = &size
		} else if dockerStatus.DiskUsageError != "" {
			slog.Warn("Bob Docker system size unavailable", "err", dockerStatus.DiskUsageError)
		}
	}
	if row.DockerSystemSize == nil {
		var existing struct {
			DockerSystemSize *float64 `gorm:"column:docker_system_size"`
		}
		if err := db.Table("stat_k8s_hourly").Select("docker_system_size").Where("timeslot = ?", ts).Take(&existing).Error; err == nil {
			row.DockerSystemSize = existing.DockerSystemSize
		}
	}

	if err := db.Table("stat_k8s_hourly").Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&row).Error; err != nil {
		return nil, err
	}

	return app.H{"row": row}, nil
}

// rowFromMetrics is the stat_k8s_hourly and stat_k8s_10m row for metrics fetched at timeslot ts.
// phpSuffix selects the PHP metrics over the row's interval.
func rowFromMetrics(ts string, m Metrics, phpSuffix string) statmodels.K8sHourly {
	return statmodels.K8sHourly{
		Timeslot:                 ts,
		NodeCPUUsage:             m.Total("node_cpu_usage"),
		NodeCPUAllocatable:       m.Total("node_cpu_allocatable"),
		NodeMemoryUsage:          m.Total("node_memory_usage"),
		NodeMemoryAllocatable:    m.Total("node_memory_allocatable"),
		PodCPUUsage:              m.Total("pod_cpu_usage"),
		PodMemoryUsage:           m.Total("pod_memory_usage"),
		PVCStorageUsage:          m.Total("pvc_storage_usage"),
		PVCStorageCapacity:       m.Total("pvc_storage_capacity"),
		PodCount:                 int(m.Total("pod_count")),
		OriginRequests:           m.Total("origin_requests"),
		Origin5xx:                m.Total("origin_5xx"),
		OriginP95Ms:              m.Total("origin_p95_ms"),
		OriginRejected:           m.Total("origin_rejected"),
		OriginShed:               m.Total("origin_shed"),
		CacheHits:                m.Total("cache_hits"),
		CacheMisses:              m.Total("cache_misses"),
		BackendRequests:          m.Total("backend_requests"),
		BackendErrors:            m.Total("backend_errors"),
		BackendP95Ms:             m.Total("backend_p95_ms"),
		AnonRequests:             m.Total("anon_requests"),
		AnonBackendRequests:      m.Measured("anon_backend_requests"),
		AnonShed:                 m.Measured("anon_shed"),
		ZengineGeneration:        m.Total("zengine_generation"),
		VarnishGeneration:        m.Total("varnish_generation"),
		AnonConnPeak:             m.Measured("anon_conn_peak"),
		CrawlerConnPeak:          m.Measured("crawler_conn_peak"),
		CrawlerRequests:          m.Measured("crawler_requests"),
		CrawlerShed:              m.Measured("crawler_shed"),
		AnonConnLimit:            m.Measured("anon_conn_limit"),
		CrawlerConnLimit:         m.Measured("crawler_conn_limit"),
		RedisPersistMemoryUsed:   m.Measured("redis_persist_memory_used"),
		RedisPersistMemoryMax:    m.Measured("redis_persist_memory_max"),
		RedisVolatileMemoryUsed:  m.Measured("redis_volatile_memory_used"),
		RedisVolatileMemoryMax:   m.Measured("redis_volatile_memory_max"),
		RedisVolatileEvictedKeys: m.Measured("redis_volatile_evicted_keys"),
		RedisVolatileHits:        m.Measured("redis_volatile_hits"),
		RedisVolatileMisses:      m.Measured("redis_volatile_misses"),
		K8sPHP:                   phpFromMetrics(m, phpSuffix),
	}
}

func parseHourlyTimeslot(value string) (time.Time, error) {
	for _, layout := range []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05"} {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("expected RFC3339 or 2006-01-02 15:04:05")
}
