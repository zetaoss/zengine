package k8s

import (
	"context"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const bobBody = `{"status":"ok","time":"2026-08-15T12:00:00Z","result":{
"node_cpu_usage":[{"labels":{"node":"n1"},"value":0.833}],
"node_cpu_allocatable":[{"labels":{"node":"n1"},"value":1.93}],
"node_memory_usage":[{"labels":{"node":"n1"},"value":8217997312}],
"node_memory_allocatable":[{"labels":{"node":"n1"},"value":13918449664}],
"pod_cpu_usage":[{"labels":{"namespace":"ns1","pod":"web-1"},"value":0.45},{"labels":{"namespace":"ns1","pod":"web-2"},"value":0.05}],
"pod_memory_usage":[{"labels":{"namespace":"ns1","pod":"web-1"},"value":524288000}],
"pod_count":[{"labels":{},"value":2}],
"pvc_storage_usage":[{"labels":{"namespace":"ns1","persistentvolumeclaim":"db"},"value":11811160064}],
"pvc_storage_capacity":[{"labels":{"namespace":"ns1","persistentvolumeclaim":"db"},"value":106300440576}],
"origin_requests":[{"labels":{},"value":22035}],
"origin_5xx":[{"labels":{},"value":110}],
"origin_p95_ms":[{"labels":{},"value":1107.7}],
"origin_rejected":[{"labels":{},"value":5581}],
"origin_shed":[{"labels":{},"value":42}],
"cache_hits":[{"labels":{},"value":3000}],
"cache_misses":[{"labels":{},"value":6000}],
"backend_requests":[{"labels":{},"value":6500}],
"backend_errors":[{"labels":{},"value":12}],
"backend_p95_ms":[{"labels":{},"value":850.5}],
"anon_requests":[{"labels":{},"value":4000}],
"anon_backend_requests":[{"labels":{},"value":2353}],
"anon_shed":[{"labels":{},"value":35}],
"zengine_generation":[{"labels":{},"value":316}],
"varnish_generation":[{"labels":{},"value":134}],
"anon_conn_peak":[{"labels":{},"value":5}],
"crawler_requests":[{"labels":{},"value":1647}],
"crawler_shed":[{"labels":{},"value":7}],
"anon_conn_limit":[{"labels":{},"value":5}],
"redis_persist_memory_used":[{"labels":{},"value":3390760}],
"redis_persist_memory_max":[{"labels":{},"value":268435456}],
"redis_volatile_memory_used":[{"labels":{},"value":212874928}],
"redis_volatile_memory_max":[{"labels":{},"value":838860800}],
"redis_volatile_evicted_keys":[{"labels":{},"value":12}],
"redis_volatile_hits":[{"labels":{},"value":26285}]}}`

func fakeBob(t *testing.T, status int, body string, gotURL *string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if gotURL != nil {
			*gotURL = r.URL.String()
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestFetchMetrics(t *testing.T) {
	var gotURL string
	at := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	m, err := FetchMetrics(context.Background(), fakeBob(t, http.StatusOK, bobBody, &gotURL), &at)
	if err != nil {
		t.Fatal(err)
	}
	if gotURL != "/metrics/?time=2026-08-15T12%3A00%3A00Z" {
		t.Errorf("request URL = %s", gotURL)
	}
	if m.Total("pod_cpu_usage") != 0.5 || m.Total("pod_count") != 2 {
		t.Errorf("totals: pod_cpu=%v pods=%v", m.Total("pod_cpu_usage"), m.Total("pod_count"))
	}

	nodes := m.Nodes()
	if len(nodes) != 1 || nodes[0] != (NodeMetric{Name: "n1", CPUUsage: 0.833, CPUAllocatable: 1.93, MemoryUsage: 8217997312, MemoryAllocatable: 13918449664}) {
		t.Errorf("nodes=%+v", nodes)
	}
	pods := m.Pods()
	if len(pods) != 2 || pods[0] != (PodMetric{Name: "web-1", Namespace: "ns1", CPUUsage: 0.45, MemoryUsage: 524288000}) || pods[1].MemoryUsage != 0 {
		t.Errorf("pods=%+v", pods)
	}
	row := rowFromMetrics("2026-08-15 12:00:00", m, "")
	if row.OriginRequests != 22035 || row.Origin5xx != 110 || row.OriginP95Ms != 1107.7 {
		t.Errorf("origin: requests=%v 5xx=%v p95=%v", row.OriginRequests, row.Origin5xx, row.OriginP95Ms)
	}
	if row.OriginRejected != 5581 || row.OriginShed != 42 || row.CacheHits != 3000 || row.CacheMisses != 6000 {
		t.Errorf("origin: rejected=%v shed=%v hits=%v misses=%v", row.OriginRejected, row.OriginShed, row.CacheHits, row.CacheMisses)
	}
	if row.BackendRequests != 6500 || row.BackendErrors != 12 || row.BackendP95Ms != 850.5 || row.AnonRequests != 4000 {
		t.Errorf("backend: requests=%v errors=%v p95=%v anon=%v", row.BackendRequests, row.BackendErrors, row.BackendP95Ms, row.AnonRequests)
	}
	if row.ZengineGeneration != 316 || row.VarnishGeneration != 134 {
		t.Errorf("generation: zengine=%v varnish=%v", row.ZengineGeneration, row.VarnishGeneration)
	}
	if row.AnonConnPeak == nil || *row.AnonConnPeak != 5 || row.CrawlerRequests == nil || *row.CrawlerRequests != 1647 || row.CrawlerShed == nil || *row.CrawlerShed != 7 {
		t.Errorf("conn/crawler: anon peak=%v requests=%v shed=%v", row.AnonConnPeak, row.CrawlerRequests, row.CrawlerShed)
	}
	if row.AnonBackendRequests == nil || *row.AnonBackendRequests != 2353 || row.AnonShed == nil || *row.AnonShed != 35 {
		t.Errorf("anon backend: requests=%v shed=%v", row.AnonBackendRequests, row.AnonShed)
	}
	if row.AnonConnLimit == nil || *row.AnonConnLimit != 5 || row.CrawlerConnLimit != nil {
		t.Errorf("limits: anon=%v crawler=%v", row.AnonConnLimit, row.CrawlerConnLimit)
	}
	if row.RedisPersistMemoryUsed == nil || *row.RedisPersistMemoryUsed != 3390760 || row.RedisPersistMemoryMax == nil || *row.RedisPersistMemoryMax != 268435456 {
		t.Errorf("redis persist: used=%v max=%v", row.RedisPersistMemoryUsed, row.RedisPersistMemoryMax)
	}
	if row.RedisVolatileMemoryUsed == nil || *row.RedisVolatileMemoryUsed != 212874928 || row.RedisVolatileMemoryMax == nil || *row.RedisVolatileMemoryMax != 838860800 {
		t.Errorf("redis volatile: used=%v max=%v", row.RedisVolatileMemoryUsed, row.RedisVolatileMemoryMax)
	}
	if row.RedisVolatileEvictedKeys == nil || *row.RedisVolatileEvictedKeys != 12 || row.RedisVolatileHits == nil || *row.RedisVolatileHits != 26285 || row.RedisVolatileMisses != nil {
		t.Errorf("redis counters: evicted=%v hits=%v misses=%v", row.RedisVolatileEvictedKeys, row.RedisVolatileHits, row.RedisVolatileMisses)
	}
	if row.CrawlerConnPeak != nil {
		t.Errorf("crawler peak not returned by bob should be nil, got %v", *row.CrawlerConnPeak)
	}
	pvcs := m.PVCs()
	if len(pvcs) != 1 || pvcs[0].Name != "db" || pvcs[0].Namespace != "ns1" || math.Abs(pvcs[0].UsagePercent-11.11111111111111) > 1e-12 {
		t.Errorf("pvcs=%+v", pvcs)
	}
}

func TestFetchMetricsErrors(t *testing.T) {
	if _, err := FetchMetrics(context.Background(), "", nil); err == nil || !strings.Contains(err.Error(), "BOB_ENDPOINT") {
		t.Errorf("empty endpoint: %v", err)
	}
	_, err := FetchMetrics(context.Background(), fakeBob(t, http.StatusBadGateway, `{"status":"error","error":"pod_count: prometheus status code 400"}`, nil), nil)
	if err == nil || !strings.Contains(err.Error(), "pod_count") {
		t.Errorf("bob error: %v", err)
	}
}

func TestFetchMetricsByName(t *testing.T) {
	var gotURL string
	if _, err := FetchMetrics(context.Background(), fakeBob(t, http.StatusOK, bobBody, &gotURL), nil, "pod_count", "node_cpu_usage"); err != nil {
		t.Fatal(err)
	}
	if gotURL != "/metrics/?name=pod_count&name=node_cpu_usage" {
		t.Errorf("request URL = %s", gotURL)
	}

	_, err := FetchMetrics(context.Background(), fakeBob(t, http.StatusNotFound, `{"status":"error","error":"unknown metric: pvc_storage_usage"}`, nil), nil, hourlyMetrics...)
	if err == nil || !strings.Contains(err.Error(), "unknown metric: pvc_storage_usage") {
		t.Errorf("unknown metric: %v", err)
	}
}

func TestParseHourlyTimeslot(t *testing.T) {
	got, err := parseHourlyTimeslot("2026-08-15 12:00:00")
	if err != nil || !got.Equal(time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("got %v, %v", got, err)
	}
}
