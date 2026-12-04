package statmodels

var StatMWMetricNames = []string{
	"pages",
	"articles",
	"edits",
	"images",
	"users",
	"activeusers",
	"admins",
	"jobs",
	"main_pages",
	"main_lt300",
	"main_lt600",
}

type MWDaily struct {
	Timeslot    string `gorm:"column:timeslot;primaryKey"`
	Pages       int    `gorm:"column:pages"`
	Articles    int    `gorm:"column:articles"`
	Edits       int    `gorm:"column:edits"`
	Images      int    `gorm:"column:images"`
	Users       int    `gorm:"column:users"`
	Activeusers int    `gorm:"column:activeusers"`
	Admins      int    `gorm:"column:admins"`
	Jobs        int    `gorm:"column:jobs"`
	// Non-redirect main namespace pages, and those under 300 and 600 bytes; nil when not counted.
	MainPages *int64 `gorm:"column:main_pages"`
	MainLt300 *int64 `gorm:"column:main_lt300"`
	MainLt600 *int64 `gorm:"column:main_lt600"`
}

type MWHourly struct {
	Timeslot    string `gorm:"column:timeslot;primaryKey"`
	Pages       int    `gorm:"column:pages"`
	Articles    int    `gorm:"column:articles"`
	Edits       int    `gorm:"column:edits"`
	Images      int    `gorm:"column:images"`
	Users       int    `gorm:"column:users"`
	Activeusers int    `gorm:"column:activeusers"`
	Admins      int    `gorm:"column:admins"`
	Jobs        int    `gorm:"column:jobs"`
	// Non-redirect main namespace pages, and those under 300 and 600 bytes; nil when not counted.
	MainPages *int64 `gorm:"column:main_pages"`
	MainLt300 *int64 `gorm:"column:main_lt300"`
	MainLt600 *int64 `gorm:"column:main_lt600"`
}
