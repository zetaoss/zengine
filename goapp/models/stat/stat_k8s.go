package statmodels

var StatK8sMetricNames = []string{
	"node_cpu_usage",
	"node_cpu_allocatable",
	"node_memory_usage",
	"node_memory_allocatable",
	"pod_cpu_usage",
	"pod_memory_usage",
	"pvc_storage_usage",
	"pvc_storage_capacity",
	"pod_count",
	"defender_fighting_ratio",
	"defender_max_level",
	"origin_requests",
	"origin_5xx",
	"origin_p95_ms",
	"origin_rejected",
	"origin_shed",
	"cache_hits",
	"cache_misses",
	"backend_requests",
	"backend_errors",
	"backend_p95_ms",
	"anon_requests",
}

type K8sHourly struct {
	Timeslot              string  `gorm:"column:timeslot;primaryKey"`
	NodeCPUUsage          float64 `gorm:"column:node_cpu_usage"`
	NodeCPUAllocatable    float64 `gorm:"column:node_cpu_allocatable"`
	NodeMemoryUsage       float64 `gorm:"column:node_memory_usage"`
	NodeMemoryAllocatable float64 `gorm:"column:node_memory_allocatable"`
	PodCPUUsage           float64 `gorm:"column:pod_cpu_usage"`
	PodMemoryUsage        float64 `gorm:"column:pod_memory_usage"`
	PVCStorageUsage       float64 `gorm:"column:pvc_storage_usage"`
	PVCStorageCapacity    float64 `gorm:"column:pvc_storage_capacity"`
	PodCount              int     `gorm:"column:pod_count"`
	DefenderFightingRatio float64 `gorm:"column:defender_fighting_ratio"`
	DefenderMaxLevel      float64 `gorm:"column:defender_max_level"`
	OriginRequests        float64 `gorm:"column:origin_requests"`
	Origin5xx             float64 `gorm:"column:origin_5xx"`
	OriginP95Ms           float64 `gorm:"column:origin_p95_ms"`
	OriginRejected        float64 `gorm:"column:origin_rejected"`
	OriginShed            float64 `gorm:"column:origin_shed"`
	CacheHits             float64 `gorm:"column:cache_hits"`
	CacheMisses           float64 `gorm:"column:cache_misses"`
	BackendRequests       float64 `gorm:"column:backend_requests"`
	BackendErrors         float64 `gorm:"column:backend_errors"`
	BackendP95Ms          float64 `gorm:"column:backend_p95_ms"`
	AnonRequests          float64 `gorm:"column:anon_requests"`
}

type K8sDaily struct {
	Timeslot              string  `gorm:"column:timeslot;primaryKey"`
	NodeCPUUsage          float64 `gorm:"column:node_cpu_usage"`
	NodeCPUAllocatable    float64 `gorm:"column:node_cpu_allocatable"`
	NodeMemoryUsage       float64 `gorm:"column:node_memory_usage"`
	NodeMemoryAllocatable float64 `gorm:"column:node_memory_allocatable"`
	PodCPUUsage           float64 `gorm:"column:pod_cpu_usage"`
	PodMemoryUsage        float64 `gorm:"column:pod_memory_usage"`
	PVCStorageUsage       float64 `gorm:"column:pvc_storage_usage"`
	PVCStorageCapacity    float64 `gorm:"column:pvc_storage_capacity"`
	PodCount              int     `gorm:"column:pod_count"`
	DefenderFightingRatio float64 `gorm:"column:defender_fighting_ratio"`
	DefenderMaxLevel      float64 `gorm:"column:defender_max_level"`
	OriginRequests        float64 `gorm:"column:origin_requests"`
	Origin5xx             float64 `gorm:"column:origin_5xx"`
	OriginP95Ms           float64 `gorm:"column:origin_p95_ms"`
	OriginRejected        float64 `gorm:"column:origin_rejected"`
	OriginShed            float64 `gorm:"column:origin_shed"`
	CacheHits             float64 `gorm:"column:cache_hits"`
	CacheMisses           float64 `gorm:"column:cache_misses"`
	BackendRequests       float64 `gorm:"column:backend_requests"`
	BackendErrors         float64 `gorm:"column:backend_errors"`
	BackendP95Ms          float64 `gorm:"column:backend_p95_ms"`
	AnonRequests          float64 `gorm:"column:anon_requests"`
}
