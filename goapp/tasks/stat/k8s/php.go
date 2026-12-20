package k8s

import (
	"slices"

	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
)

// tenMinSuffix names bob's PHP metrics over 10 minutes; without it they cover an hour.
const tenMinSuffix = "_10m"

// phpKinds are the request kinds (label kind) of php_cpu and php_requests.
var phpKinds = []string{"index_get", "api_get", "edit", "api_post", "other"}

func withPHPMetrics(suffix string) []string {
	return append(slices.Clone(baseMetrics), "php_cpu"+suffix, "php_requests"+suffix, "php_cpu_actual"+suffix)
}

// phpFromMetrics is the PHP part of a row. The site always has PHP requests, so an interval with none
// was not collected (collector down, or its log format not matched) and its kinds are nil, not 0.
// Requests without a CPU series are also a failed measurement; a CPU series of 0 is a valid one.
func phpFromMetrics(m Metrics, suffix string) statmodels.K8sPHP {
	var php statmodels.K8sPHP
	php.PHPCPUActual = m.Measured("php_cpu_actual" + suffix)
	if m.Total("php_requests"+suffix) <= 0 {
		return php
	}
	cols := php.ByName()
	cpu := m.byLabels("php_cpu"+suffix, "kind")
	requests := m.byLabels("php_requests"+suffix, "kind")
	for _, kind := range phpKinds {
		key := [2]string{kind}
		if _, ok := cpu[key]; !ok && requests[key] > 0 {
			return php
		}
	}
	for _, kind := range phpKinds {
		c, r := cpu[[2]string{kind}], requests[[2]string{kind}]
		*cols["php_cpu_"+kind] = &c
		*cols["php_requests_"+kind] = &r
	}
	return php
}

// meanPHP averages the hours that have every column, so all columns of the result cover the same hours.
func meanPHP(hours []statmodels.K8sPHP) statmodels.K8sPHP {
	sums := map[string]float64{}
	n := 0
	for i := range hours {
		cols := hours[i].ByName()
		if !complete(cols) {
			continue
		}
		n++
		for name, v := range cols {
			sums[name] += **v
		}
	}
	var mean statmodels.K8sPHP
	if n == 0 {
		return mean
	}
	for name, col := range mean.ByName() {
		avg := sums[name] / float64(n)
		*col = &avg
	}
	return mean
}

func complete(cols map[string]**float64) bool {
	for _, v := range cols {
		if *v == nil {
			return false
		}
	}
	return true
}
