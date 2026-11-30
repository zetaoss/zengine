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
		{Timeslot: from.Add(2 * time.Hour), Name: "sum_responseStatusMap", Value: `[{"key":200,"requests":90},{"key":503,"requests":10}]`},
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

	statuses, ok := payload["sum_responseStatusMap"].([]any)
	if !ok {
		t.Fatalf("sum_responseStatusMap type mismatch: %T", payload["sum_responseStatusMap"])
	}
	entries, ok := statuses[2].([]any)
	if !ok || len(entries) != 2 {
		t.Fatalf("sum_responseStatusMap[2]=%v", statuses[2])
	}
	if statuses[0] != nil {
		t.Fatalf("sum_responseStatusMap[0]=%v, expected nil", statuses[0])
	}
}

func TestBuildK8sPayloadIncludesPVCStorage(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	rows := []statmodels.K8sHourly{
		{Timeslot: from.Format("2006-01-02 15:04:05"), PVCStorageUsage: 11 * 1024 * 1024 * 1024, PVCStorageCapacity: 100 * 1024 * 1024 * 1024, DefenderFightingRatio: 0.25, DefenderMaxLevel: 7},
		{Timeslot: to.Format("2006-01-02 15:04:05"), PVCStorageUsage: 1},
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
	fightingRatio, ok := payload["defender_fighting_ratio"].([]any)
	if !ok || fightingRatio[0] != 0.25 {
		t.Fatalf("defender_fighting_ratio=%v", payload["defender_fighting_ratio"])
	}
	maxLevel, ok := payload["defender_max_level"].([]any)
	if !ok || maxLevel[0] != float64(7) {
		t.Fatalf("defender_max_level=%v", payload["defender_max_level"])
	}
}

func TestBuildK8sDailyPayloadIncludesPVCStorage(t *testing.T) {
	t.Parallel()

	from := time.Date(2026, 3, 16, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)
	rows := []statmodels.K8sDaily{
		{Timeslot: from.Format("2006-01-02"), PVCStorageUsage: 12 * 1024 * 1024 * 1024, PVCStorageCapacity: 100 * 1024 * 1024 * 1024, DefenderFightingRatio: 0.5, DefenderMaxLevel: 9},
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
	fightingRatio, ok := payload["defender_fighting_ratio"].([]any)
	if !ok || fightingRatio[0] != 0.5 {
		t.Fatalf("defender_fighting_ratio=%v", payload["defender_fighting_ratio"])
	}
	maxLevel, ok := payload["defender_max_level"].([]any)
	if !ok || maxLevel[0] != float64(9) {
		t.Fatalf("defender_max_level=%v", payload["defender_max_level"])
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
