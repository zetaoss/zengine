package statmodels

type GCPCost struct {
	Month    string  `gorm:"column:month;primaryKey" json:"month"`
	Currency string  `gorm:"column:currency;primaryKey" json:"currency"`
	Cost     float64 `gorm:"column:cost" json:"cost"`
}
