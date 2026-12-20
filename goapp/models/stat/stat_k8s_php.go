package statmodels

// K8sPHP is PHP-FPM by request kind: CPU in cores and requests per hour over the row's interval.
// PHPCPUActual is the container's own CPU, to compare with the sum of the kinds. The kinds are all
// nil when nothing was collected; a kind without requests is 0.
type K8sPHP struct {
	PHPCPUIndexGet      *float64 `gorm:"column:php_cpu_index_get"`
	PHPCPUAPIGet        *float64 `gorm:"column:php_cpu_api_get"`
	PHPCPUEdit          *float64 `gorm:"column:php_cpu_edit"`
	PHPCPUAPIPost       *float64 `gorm:"column:php_cpu_api_post"`
	PHPCPUOther         *float64 `gorm:"column:php_cpu_other"`
	PHPCPUActual        *float64 `gorm:"column:php_cpu_actual"`
	PHPRequestsIndexGet *float64 `gorm:"column:php_requests_index_get"`
	PHPRequestsAPIGet   *float64 `gorm:"column:php_requests_api_get"`
	PHPRequestsEdit     *float64 `gorm:"column:php_requests_edit"`
	PHPRequestsAPIPost  *float64 `gorm:"column:php_requests_api_post"`
	PHPRequestsOther    *float64 `gorm:"column:php_requests_other"`
}

// ByName returns the values by column name.
func (p *K8sPHP) ByName() map[string]**float64 {
	return map[string]**float64{
		"php_cpu_index_get":      &p.PHPCPUIndexGet,
		"php_cpu_api_get":        &p.PHPCPUAPIGet,
		"php_cpu_edit":           &p.PHPCPUEdit,
		"php_cpu_api_post":       &p.PHPCPUAPIPost,
		"php_cpu_other":          &p.PHPCPUOther,
		"php_cpu_actual":         &p.PHPCPUActual,
		"php_requests_index_get": &p.PHPRequestsIndexGet,
		"php_requests_api_get":   &p.PHPRequestsAPIGet,
		"php_requests_edit":      &p.PHPRequestsEdit,
		"php_requests_api_post":  &p.PHPRequestsAPIPost,
		"php_requests_other":     &p.PHPRequestsOther,
	}
}
