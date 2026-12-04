package statmodels

// GSCInspection is one URL Inspection result for a sampled page. Day is the Pacific date the
// Search Console quota counts it in.
type GSCInspection struct {
	ID              uint64  `gorm:"column:id;primaryKey"`
	Day             string  `gorm:"column:day"`
	InspectedAt     string  `gorm:"column:inspected_at"`
	PageID          int64   `gorm:"column:page_id"`
	Title           string  `gorm:"column:title"`
	URL             string  `gorm:"column:url"`
	Verdict         string  `gorm:"column:verdict"`
	CoverageState   string  `gorm:"column:coverage_state"`
	IndexingState   string  `gorm:"column:indexing_state"`
	PageFetchState  string  `gorm:"column:page_fetch_state"`
	RobotsTxtState  string  `gorm:"column:robots_txt_state"`
	LastCrawlTime   *string `gorm:"column:last_crawl_time"`
	GoogleCanonical string  `gorm:"column:google_canonical"`
}

// GSCSitemapDaily is the day's latest snapshot of the submitted sitemaps (Pacific date).
type GSCSitemapDaily struct {
	Timeslot       string  `gorm:"column:timeslot;primaryKey"`
	Sitemaps       int     `gorm:"column:sitemaps"`
	Submitted      int64   `gorm:"column:submitted"`
	Errors         int64   `gorm:"column:errors"`
	Warnings       int64   `gorm:"column:warnings"`
	Pending        int     `gorm:"column:pending"`
	LastDownloaded *string `gorm:"column:last_downloaded"`
}
