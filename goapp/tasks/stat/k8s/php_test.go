package k8s

import (
	"slices"
	"testing"

	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
)

func phpSample(kind string, v float64) Sample {
	return Sample{Labels: map[string]string{"kind": kind}, Value: v}
}

func TestPHPMetricNames(t *testing.T) {
	if !slices.Contains(hourlyMetrics, "php_cpu") || slices.Contains(hourlyMetrics, "php_cpu_10m") {
		t.Errorf("hourly metrics = %v", hourlyMetrics)
	}
	if !slices.Contains(tenMinMetrics, "php_cpu_10m") || slices.Contains(tenMinMetrics, "php_cpu") {
		t.Errorf("10m metrics = %v", tenMinMetrics)
	}
}

func TestPHPFromMetrics(t *testing.T) {
	m := Metrics{
		"php_cpu_10m":        {phpSample("index_get", 0.5), phpSample("edit", 0.1)},
		"php_requests_10m":   {phpSample("index_get", 9000), phpSample("edit", 600)},
		"php_cpu_actual_10m": {{Value: 0.65}},
		"php_cpu":            {phpSample("index_get", 99)},
		"php_requests":       {phpSample("index_get", 99)},
	}
	php := phpFromMetrics(m, tenMinSuffix)
	if *php.PHPCPUIndexGet != 0.5 || *php.PHPCPUEdit != 0.1 || *php.PHPRequestsEdit != 600 || *php.PHPCPUActual != 0.65 {
		t.Errorf("php = %+v", php)
	}
	if php.PHPCPUAPIPost == nil || *php.PHPCPUAPIPost != 0 || php.PHPRequestsAPIPost == nil || *php.PHPRequestsAPIPost != 0 {
		t.Errorf("a kind without requests must be 0: %+v", php)
	}

	for name, requests := range map[string][]Sample{
		"collector down":     nil,
		"format not matched": {phpSample("index_get", 0), phpSample("edit", 0)},
	} {
		m["php_requests_10m"] = requests
		php := phpFromMetrics(m, tenMinSuffix)
		for col, v := range php.ByName() {
			if (*v != nil) != (col == "php_cpu_actual") {
				t.Errorf("%s: %s = %v", name, col, *v)
			}
		}
	}
}

func TestAggregateDailyPHP(t *testing.T) {
	hour := func(ts string, cpu, requests, actual float64, collected bool) statmodels.K8sHourly {
		m := Metrics{"php_cpu_actual": {{Value: actual}}}
		if collected {
			m["php_cpu"] = []Sample{phpSample("index_get", cpu)}
			m["php_requests"] = []Sample{phpSample("index_get", requests)}
		}
		return rowFromMetrics(ts, m, "")
	}
	rows := aggregateDaily([]statmodels.K8sHourly{
		hour("2026-12-20 01:00:00", 0.2, 1000, 0.3, true),
		hour("2026-12-20 02:00:00", 0.6, 3000, 0.7, true),
		hour("2026-12-20 03:00:00", 0, 0, 9, false),
		hour("2026-12-21 02:00:00", 0, 0, 9, false),
	})
	if len(rows) != 2 {
		t.Fatalf("rows = %d", len(rows))
	}
	d := rows[0]
	if *d.PHPCPUIndexGet != 0.4 || *d.PHPRequestsIndexGet != 2000 || *d.PHPCPUActual != 0.5 || *d.PHPCPUEdit != 0 {
		t.Errorf("daily php = %v cores, %v/h, actual %v, edit %v", *d.PHPCPUIndexGet, *d.PHPRequestsIndexGet, *d.PHPCPUActual, *d.PHPCPUEdit)
	}
	for col, v := range rows[1].ByName() {
		if *v != nil {
			t.Errorf("day without collected hours: %s = %v", col, **v)
		}
	}
}
