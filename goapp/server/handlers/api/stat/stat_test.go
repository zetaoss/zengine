package stat

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/tasks/stat/k8s"
)

func TestHourlyEndUTC(t *testing.T) {
	t.Parallel()

	a := hourlyEndUTC(time.Date(2026, 3, 16, 16, 7, 0, 0, time.UTC), 10)
	if got := a.Format(time.RFC3339); got != "2026-03-16T15:00:00Z" {
		t.Fatalf("hourlyEndUTC before cutoff = %s", got)
	}

	b := hourlyEndUTC(time.Date(2026, 3, 16, 16, 10, 0, 0, time.UTC), 10)
	if got := b.Format(time.RFC3339); got != "2026-03-16T16:00:00Z" {
		t.Fatalf("hourlyEndUTC at cutoff = %s", got)
	}
}

func TestBuildHourlyPayload(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	to := from.Add(47 * time.Hour)
	rows := []statmodels.StatCF{
		{Timeslot: from.Add(2 * time.Hour), Name: "sum_requests", Value: "123"},
		{Timeslot: from.Add(2 * time.Hour), Name: "sum_browserMap", Value: "{\"Chrome\":10}"},
		{Timeslot: from.Add(2 * time.Hour), Name: "sum_ipClassMap", Value: `[{"key":"searchEngine","requests":10},{"key":"noRecord","requests":90}]`},
	}

	payload := buildCFHourlyPayload(from, to, rows)
	timeslots, ok := payload["timeslots"].([]string)
	if !ok {
		t.Fatalf("timeslots type mismatch: %T", payload["timeslots"])
	}
	if len(timeslots) != 48 {
		t.Fatalf("timeslots len=%d", len(timeslots))
	}

	requests, ok := payload["sum_requests"].([]any)
	if !ok {
		t.Fatalf("sum_requests type mismatch: %T", payload["sum_requests"])
	}
	if requests[2] != float64(123) {
		t.Fatalf("sum_requests[2]=%v", requests[2])
	}

	classes, ok := payload["sum_ipClassMap"].([]any)
	if !ok {
		t.Fatalf("sum_ipClassMap type mismatch: %T", payload["sum_ipClassMap"])
	}
	entries, ok := classes[2].([]any)
	if !ok || len(entries) != 2 {
		t.Fatalf("sum_ipClassMap[2]=%v", classes[2])
	}
	if classes[0] != nil {
		t.Fatalf("sum_ipClassMap[0]=%v, expected nil", classes[0])
	}
}

func TestBuildK8sPayloadIncludesPVCStorage(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	rows := []statmodels.K8sHourly{
		{Timeslot: from.Format("2006-01-02 15:04:05"), PVCStorageUsage: 11 * 1024 * 1024 * 1024, PVCStorageCapacity: 100 * 1024 * 1024 * 1024, OriginRequests: 22035, Origin5xx: 110, OriginP95Ms: 1107.7, OriginRejected: 5581, OriginShed: 42, CacheHits: 3000, CacheMisses: 6000, BackendRequests: 6500, BackendErrors: 12, BackendP95Ms: 850.5, AnonRequests: 4000},
		{Timeslot: to.Format("2006-01-02 15:04:05"), PVCStorageUsage: 1, OriginRequests: 100, OriginRejected: 3},
	}

	payload := buildK8sPayload(from, to, time.Hour, rows)
	storage, ok := payload["pvc_storage_usage"].([]any)
	if !ok {
		t.Fatalf("pvc_storage_usage type mismatch: %T", payload["pvc_storage_usage"])
	}
	if storage[0] != float64(11*1024*1024*1024) {
		t.Fatalf("pvc_storage_usage[0]=%v", storage[0])
	}
	if storage[1] != nil {
		t.Fatalf("pvc_storage_usage[1]=%v, expected nil", storage[1])
	}
	capacity, ok := payload["pvc_storage_capacity"].([]any)
	if !ok || capacity[0] != float64(100*1024*1024*1024) {
		t.Fatalf("pvc_storage_capacity=%v", payload["pvc_storage_capacity"])
	}
	if capacity[1] != nil {
		t.Fatalf("pvc_storage_capacity[1]=%v, expected nil", capacity[1])
	}
	for name, want := range map[string]float64{"origin_requests": 22035, "origin_5xx": 110, "origin_p95_ms": 1107.7} {
		values, ok := payload[name].([]any)
		if !ok || values[0] != want {
			t.Fatalf("%s=%v", name, payload[name])
		}
	}
	if values, ok := payload["origin_rejected"].([]any); !ok || values[0] != float64(5581) || values[1] != float64(3) {
		t.Fatalf("origin_rejected=%v", payload["origin_rejected"])
	}
	// The second row has ingress values but no Varnish counters yet.
	for name, want := range map[string]float64{"origin_shed": 42, "cache_hits": 3000, "cache_misses": 6000, "backend_requests": 6500, "backend_errors": 12, "backend_p95_ms": 850.5, "anon_requests": 4000} {
		values, ok := payload[name].([]any)
		if !ok || values[0] != want || values[1] != nil {
			t.Fatalf("%s=%v", name, payload[name])
		}
	}
}

func TestBuildK8sPayloadLeavesUnmeasuredBackendLatencyEmpty(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	rows := []statmodels.K8sHourly{{Timeslot: from.Format("2006-01-02 15:04:05"), CacheHits: 5, CacheMisses: 5, BackendRequests: 9}}

	payload := buildK8sPayload(from, from, time.Hour, rows)
	if values, ok := payload["backend_requests"].([]any); !ok || values[0] != float64(9) {
		t.Fatalf("backend_requests=%v", payload["backend_requests"])
	}
	if values, ok := payload["backend_p95_ms"].([]any); !ok || values[0] != nil {
		t.Fatalf("backend_p95_ms=%v", payload["backend_p95_ms"])
	}
}

func TestBuildK8sDailyPayloadIncludesPVCStorage(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	rows := []statmodels.K8sDaily{
		{Timeslot: from.Format("2006-01-02"), PVCStorageUsage: 12 * 1024 * 1024 * 1024, PVCStorageCapacity: 100 * 1024 * 1024 * 1024, OriginRequests: 500000, Origin5xx: 1200, OriginP95Ms: 950, OriginRejected: 90000, OriginShed: 700, CacheHits: 80000, CacheMisses: 160000, BackendRequests: 170000, BackendErrors: 300, BackendP95Ms: 900, AnonRequests: 100000},
		{Timeslot: to.Format("2006-01-02"), PVCStorageUsage: 1},
	}

	payload := buildK8sDailyPayload(from, to, rows)
	storage, ok := payload["pvc_storage_usage"].([]any)
	if !ok {
		t.Fatalf("pvc_storage_usage type mismatch: %T", payload["pvc_storage_usage"])
	}
	if storage[0] != float64(12*1024*1024*1024) {
		t.Fatalf("pvc_storage_usage[0]=%v", storage[0])
	}
	if storage[1] != nil {
		t.Fatalf("pvc_storage_usage[1]=%v, expected nil", storage[1])
	}
	capacity, ok := payload["pvc_storage_capacity"].([]any)
	if !ok || capacity[0] != float64(100*1024*1024*1024) {
		t.Fatalf("pvc_storage_capacity=%v", payload["pvc_storage_capacity"])
	}
	if capacity[1] != nil {
		t.Fatalf("pvc_storage_capacity[1]=%v, expected nil", capacity[1])
	}
	for name, want := range map[string]float64{"origin_requests": 500000, "origin_5xx": 1200, "origin_p95_ms": 950, "origin_rejected": 90000, "origin_shed": 700, "cache_hits": 80000, "cache_misses": 160000, "backend_requests": 170000, "backend_errors": 300, "backend_p95_ms": 900, "anon_requests": 100000} {
		values, ok := payload[name].([]any)
		if !ok || values[0] != want || values[1] != nil {
			t.Fatalf("%s=%v", name, payload[name])
		}
	}
}

func TestParseDays(t *testing.T) {
	t.Parallel()

	for days, ok := range map[string]bool{"240": true, "28": false, "180": false, "365": false, "x": false} {
		r := httptest.NewRequest("GET", "/api/stat/cf-analytics/daily/"+days, nil)
		r.SetPathValue("days", days)
		if got, gotOK := parseDays(r); gotOK != ok || (ok && got != 240) {
			t.Errorf("parseDays(%q) = %d, %v; want ok=%v", days, got, gotOK, ok)
		}
	}
}

func TestBuildK8sPayloadTenMinutes(t *testing.T) {
	t.Parallel()

	to := time.Date(2026, 11, 30, 1, 0, 0, 0, time.UTC)
	from := to.Add(-(k8s.TenMinSlots - 1) * k8s.TenMinStep)
	rows := []statmodels.K8sHourly{{Timeslot: "2026-11-30 00:50:00", PodCount: 4}}

	payload := buildK8sPayload(from, to, k8s.TenMinStep, rows)
	timeslots, ok := payload["timeslots"].([]string)
	if !ok || len(timeslots) != k8s.TenMinSlots {
		t.Fatalf("timeslots=%v", payload["timeslots"])
	}
	if timeslots[0] != "2026-11-28T01:10:00Z" || timeslots[len(timeslots)-2] != "2026-11-30T00:50:00Z" {
		t.Fatalf("timeslots[0]=%s, [-2]=%s", timeslots[0], timeslots[len(timeslots)-2])
	}
	pods, ok := payload["pod_count"].([]any)
	if !ok || pods[len(pods)-2] != float64(4) || pods[len(pods)-1] != nil {
		t.Fatalf("pod_count tail=%v", pods[len(pods)-2:])
	}
}

func TestBuildK8sPayloadLeavesUnmeasuredGenerationEmpty(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	rows := []statmodels.K8sHourly{
		{Timeslot: from.Format("2006-01-02 15:04:05")},
		{Timeslot: from.Add(time.Hour).Format("2006-01-02 15:04:05"), ZengineGeneration: 316, VarnishGeneration: 134},
	}

	payload := buildK8sPayload(from, from.Add(time.Hour), time.Hour, rows)
	if values, ok := payload["zengine_generation"].([]any); !ok || values[0] != nil || values[1] != float64(316) {
		t.Fatalf("zengine_generation=%v", payload["zengine_generation"])
	}
	if values, ok := payload["varnish_generation"].([]any); !ok || values[0] != nil || values[1] != float64(134) {
		t.Fatalf("varnish_generation=%v", payload["varnish_generation"])
	}
}

func TestBuildK8sPayloadLeavesUncollectedConnEmpty(t *testing.T) {
	t.Parallel()

	zero := 0.0
	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	rows := []statmodels.K8sHourly{
		{Timeslot: from.Format("2006-01-02 15:04:05")},
		{Timeslot: from.Add(time.Hour).Format("2006-01-02 15:04:05"), AnonConnPeak: &zero},
	}

	payload := buildK8sPayload(from, from.Add(time.Hour), time.Hour, rows)
	if values, ok := payload["anon_conn_peak"].([]any); !ok || values[0] != nil || values[1] != float64(0) {
		t.Fatalf("anon_conn_peak=%v", payload["anon_conn_peak"])
	}
}
