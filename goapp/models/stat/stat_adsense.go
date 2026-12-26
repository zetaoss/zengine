package statmodels

type AdSensePayment struct {
	PaidOn   string  `gorm:"column:paid_on;primaryKey"`
	Currency string  `gorm:"column:currency;primaryKey"`
	Amount   float64 `gorm:"column:amount"`
}
