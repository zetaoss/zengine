package statmodels

import "time"

var StatGAMetricNames = []string{
	"active_users",
	"screen_page_views",
	"sessions",
}

type GA struct {
	Timeslot        string `gorm:"column:timeslot;primaryKey"`
	ActiveUsers     int    `gorm:"column:active_users"`
	ScreenPageViews int    `gorm:"column:screen_page_views"`
	Sessions        int    `gorm:"column:sessions"`
}

type GAMonthly struct {
	Timeslot        string    `gorm:"column:timeslot;primaryKey"`
	ActiveUsers     uint64    `gorm:"column:active_users"`
	Sessions        uint64    `gorm:"column:sessions"`
	ScreenPageViews uint64    `gorm:"column:screen_page_views"`
	ThroughDate     string    `gorm:"column:through_date"`
	FetchedAt       time.Time `gorm:"column:fetched_at"`
}
