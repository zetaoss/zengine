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
	"anon_backend_requests",
	"anon_shed",
	"zengine_generation",
	"varnish_generation",
	"anon_conn_peak",
	"crawler_conn_peak",
	"crawler_requests",
	"crawler_shed",
	"anon_conn_limit",
	"crawler_conn_limit",
	"docker_system_size",
	"redis_persist_memory_used",
	"redis_persist_memory_max",
	"redis_volatile_memory_used",
	"redis_volatile_memory_max",
	"redis_volatile_evicted_keys",
	"redis_volatile_hits",
	"redis_volatile_misses",
	"php_cpu_index_get",
	"php_cpu_api_get",
	"php_cpu_edit",
	"php_cpu_api_post",
	"php_cpu_other",
	"php_cpu_actual",
	"php_requests_index_get",
	"php_requests_api_get",
	"php_requests_edit",
	"php_requests_api_post",
	"php_requests_other",
}

type K8sHourly struct {
	Timeslot                 string   `gorm:"column:timeslot;primaryKey"`
	NodeCPUUsage             float64  `gorm:"column:node_cpu_usage"`
	NodeCPUAllocatable       float64  `gorm:"column:node_cpu_allocatable"`
	NodeMemoryUsage          float64  `gorm:"column:node_memory_usage"`
	NodeMemoryAllocatable    float64  `gorm:"column:node_memory_allocatable"`
	PodCPUUsage              float64  `gorm:"column:pod_cpu_usage"`
	PodMemoryUsage           float64  `gorm:"column:pod_memory_usage"`
	PVCStorageUsage          float64  `gorm:"column:pvc_storage_usage"`
	PVCStorageCapacity       float64  `gorm:"column:pvc_storage_capacity"`
	PodCount                 int      `gorm:"column:pod_count"`
	OriginRequests           float64  `gorm:"column:origin_requests"`
	Origin5xx                float64  `gorm:"column:origin_5xx"`
	OriginP95Ms              float64  `gorm:"column:origin_p95_ms"`
	OriginRejected           float64  `gorm:"column:origin_rejected"`
	OriginShed               float64  `gorm:"column:origin_shed"`
	CacheHits                float64  `gorm:"column:cache_hits"`
	CacheMisses              float64  `gorm:"column:cache_misses"`
	BackendRequests          float64  `gorm:"column:backend_requests"`
	BackendErrors            float64  `gorm:"column:backend_errors"`
	BackendP95Ms             float64  `gorm:"column:backend_p95_ms"`
	AnonRequests             float64  `gorm:"column:anon_requests"`
	AnonBackendRequests      *float64 `gorm:"column:anon_backend_requests"`
	AnonShed                 *float64 `gorm:"column:anon_shed"`
	ZengineGeneration        float64  `gorm:"column:zengine_generation"`
	VarnishGeneration        float64  `gorm:"column:varnish_generation"`
	AnonConnPeak             *float64 `gorm:"column:anon_conn_peak"`
	CrawlerConnPeak          *float64 `gorm:"column:crawler_conn_peak"`
	CrawlerRequests          *float64 `gorm:"column:crawler_requests"`
	CrawlerShed              *float64 `gorm:"column:crawler_shed"`
	AnonConnLimit            *float64 `gorm:"column:anon_conn_limit"`
	CrawlerConnLimit         *float64 `gorm:"column:crawler_conn_limit"`
	DockerSystemSize         *float64 `gorm:"column:docker_system_size"`
	RedisPersistMemoryUsed   *float64 `gorm:"column:redis_persist_memory_used"`
	RedisPersistMemoryMax    *float64 `gorm:"column:redis_persist_memory_max"`
	RedisVolatileMemoryUsed  *float64 `gorm:"column:redis_volatile_memory_used"`
	RedisVolatileMemoryMax   *float64 `gorm:"column:redis_volatile_memory_max"`
	RedisVolatileEvictedKeys *float64 `gorm:"column:redis_volatile_evicted_keys"`
	RedisVolatileHits        *float64 `gorm:"column:redis_volatile_hits"`
	RedisVolatileMisses      *float64 `gorm:"column:redis_volatile_misses"`
	K8sPHP                   `gorm:"embedded"`
}

type K8sDaily struct {
	Timeslot                 string   `gorm:"column:timeslot;primaryKey"`
	NodeCPUUsage             float64  `gorm:"column:node_cpu_usage"`
	NodeCPUAllocatable       float64  `gorm:"column:node_cpu_allocatable"`
	NodeMemoryUsage          float64  `gorm:"column:node_memory_usage"`
	NodeMemoryAllocatable    float64  `gorm:"column:node_memory_allocatable"`
	PodCPUUsage              float64  `gorm:"column:pod_cpu_usage"`
	PodMemoryUsage           float64  `gorm:"column:pod_memory_usage"`
	PVCStorageUsage          float64  `gorm:"column:pvc_storage_usage"`
	PVCStorageCapacity       float64  `gorm:"column:pvc_storage_capacity"`
	PodCount                 int      `gorm:"column:pod_count"`
	OriginRequests           float64  `gorm:"column:origin_requests"`
	Origin5xx                float64  `gorm:"column:origin_5xx"`
	OriginP95Ms              float64  `gorm:"column:origin_p95_ms"`
	OriginRejected           float64  `gorm:"column:origin_rejected"`
	OriginShed               float64  `gorm:"column:origin_shed"`
	CacheHits                float64  `gorm:"column:cache_hits"`
	CacheMisses              float64  `gorm:"column:cache_misses"`
	BackendRequests          float64  `gorm:"column:backend_requests"`
	BackendErrors            float64  `gorm:"column:backend_errors"`
	BackendP95Ms             float64  `gorm:"column:backend_p95_ms"`
	AnonRequests             float64  `gorm:"column:anon_requests"`
	AnonBackendRequests      *float64 `gorm:"column:anon_backend_requests"`
	AnonShed                 *float64 `gorm:"column:anon_shed"`
	ZengineGeneration        float64  `gorm:"column:zengine_generation"`
	VarnishGeneration        float64  `gorm:"column:varnish_generation"`
	AnonConnPeak             *float64 `gorm:"column:anon_conn_peak"`
	CrawlerConnPeak          *float64 `gorm:"column:crawler_conn_peak"`
	CrawlerRequests          *float64 `gorm:"column:crawler_requests"`
	CrawlerShed              *float64 `gorm:"column:crawler_shed"`
	AnonConnLimit            *float64 `gorm:"column:anon_conn_limit"`
	CrawlerConnLimit         *float64 `gorm:"column:crawler_conn_limit"`
	DockerSystemSize         *float64 `gorm:"column:docker_system_size"`
	RedisPersistMemoryUsed   *float64 `gorm:"column:redis_persist_memory_used"`
	RedisPersistMemoryMax    *float64 `gorm:"column:redis_persist_memory_max"`
	RedisVolatileMemoryUsed  *float64 `gorm:"column:redis_volatile_memory_used"`
	RedisVolatileMemoryMax   *float64 `gorm:"column:redis_volatile_memory_max"`
	RedisVolatileEvictedKeys *float64 `gorm:"column:redis_volatile_evicted_keys"`
	RedisVolatileHits        *float64 `gorm:"column:redis_volatile_hits"`
	RedisVolatileMisses      *float64 `gorm:"column:redis_volatile_misses"`
	K8sPHP                   `gorm:"embedded"`
}
