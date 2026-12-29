package statmodels

import "time"

var StatCFMetricNames = []string{
	"uniq_uniques",
	"sum_requests",
	"sum_pageViews",
	"sum_bytes",
	"sum_cachedBytes",
	"sum_cachedRequests",
	"sum_browserMap",
	"sum_ipClassMap",
}

var WorkerCFMetricNames = []string{
	"uniq_uniques",
	"sum_requests",
	"sum_pageViews",
	"sum_bytes",
	"sum_cachedBytes",
	"sum_cachedRequests",
	"sum_encryptedBytes",
	"sum_encryptedRequests",
	"sum_threats",
	"sum_browserMap",
	"sum_contentTypeMap",
	"sum_clientSSLMap",
	"sum_countryMap",
	"sum_ipClassMap",
	"sum_responseStatusMap",
	"sum_threatPathingMap",
}

type StatCF struct {
	Timeslot time.Time `gorm:"column:timeslot;primaryKey"`
	Name     string    `gorm:"column:name;primaryKey"`
	Value    string    `gorm:"column:value"`
}

type CFKV struct {
	Timeslot string `gorm:"column:timeslot;primaryKey"`
	Name     string `gorm:"column:name;primaryKey"`
	Value    string `gorm:"column:value"`
}

type CFMonthly struct {
	SumRequests       *uint64 `gorm:"column:sum_requests"`
	SumPageViews      *uint64 `gorm:"column:sum_page_views"`
	SumBytes          *uint64 `gorm:"column:sum_bytes"`
	SumCachedRequests *uint64 `gorm:"column:sum_cached_requests"`
	SumCachedBytes    *uint64 `gorm:"column:sum_cached_bytes"`

	Timeslot    string    `gorm:"column:timeslot;primaryKey"`
	UniqUniques uint64    `gorm:"column:uniq_uniques"`
	ThroughDate string    `gorm:"column:through_date"`
	FetchedAt   time.Time `gorm:"column:fetched_at"`
}
