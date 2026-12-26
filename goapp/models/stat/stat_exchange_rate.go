package statmodels

type ExchangeRate struct {
	Month  string  `gorm:"column:month;primaryKey"`
	USDKRW float64 `gorm:"column:usd_krw"`
}
