package fx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"

	"gorm.io/gorm/clause"
)

const (
	ratesURL   = "https://api.frankfurter.dev/v1/"
	firstMonth = "2020-01"
	depositDay = "23"
)

type RatesTask struct{}

func NewRatesTask() *RatesTask { return &RatesTask{} }

func (j *RatesTask) Execute(ctx context.Context, taskCtx taskctx.Context, _ any) (app.H, error) {
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}
	var payments int64
	if err := db.Table("stat_adsense_payments").Where("currency = ?", "USD").Count(&payments).Error; err != nil {
		return nil, err
	}
	if payments == 0 {
		return app.H{"disabled": true}, nil
	}
	var stored []string
	if err := db.Table("stat_exchange_rates").Order("month DESC").Limit(1).Pluck("month", &stored).Error; err != nil {
		return nil, err
	}
	from := firstMonth
	if len(stored) > 0 {
		from = stored[0]
	}
	daily, err := fetchDaily(ctx, ratesURL, from+"-01", time.Now().UTC().Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	rows := monthlyRates(daily, from)
	if len(rows) == 0 {
		return app.H{"months": 0}, nil
	}
	err = db.Table("stat_exchange_rates").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "month"}},
		DoUpdates: clause.AssignmentColumns([]string{"usd_krw"}),
	}).Create(&rows).Error
	if err != nil {
		return nil, err
	}
	return app.H{"months": len(rows)}, nil
}

func fetchDaily(ctx context.Context, baseURL, from, to string) (map[string]float64, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+from+".."+to+"?base=USD&symbols=KRW", nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("exchange rates: status %d", resp.StatusCode)
	}
	var body struct {
		Rates map[string]map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&body); err != nil {
		return nil, fmt.Errorf("exchange rates: %w", err)
	}
	daily := map[string]float64{}
	for day, rates := range body.Rates {
		if rate := rates["KRW"]; rate > 0 && len(day) == len(time.DateOnly) {
			daily[day] = rate
		}
	}
	return daily, nil
}

func monthlyRates(daily map[string]float64, from string) []statmodels.ExchangeRate {
	days := make([]string, 0, len(daily))
	for day := range daily {
		days = append(days, day)
	}
	sort.Strings(days)
	rows := []statmodels.ExchangeRate{}
	for _, day := range days {
		month := day[:7]
		if month < from || day[8:] > depositDay {
			continue
		}
		if n := len(rows); n > 0 && rows[n-1].Month == month {
			rows[n-1].USDKRW = daily[day]
			continue
		}
		rows = append(rows, statmodels.ExchangeRate{Month: month, USDKRW: daily[day]})
	}
	return rows
}
