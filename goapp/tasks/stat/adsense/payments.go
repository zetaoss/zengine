package adsense

import (
	"context"
	"errors"
	"net/http"

	"github.com/zetaoss/zengine/goapp/app"
	"github.com/zetaoss/zengine/goapp/app/taskctx"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/tasks/stat/bobapi"

	"gorm.io/gorm/clause"
)

type PaymentsTask struct{}

func NewPaymentsTask() *PaymentsTask { return &PaymentsTask{} }

type payment struct {
	Date     string  `json:"date"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

func (j *PaymentsTask) Execute(ctx context.Context, taskCtx taskctx.Context, _ any) (app.H, error) {
	rows, enabled, err := fetchPayments(ctx, taskCtx.Config().API.BobEndpoint)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return app.H{"disabled": true}, nil
	}
	if len(rows) == 0 {
		return app.H{"payments": 0}, nil
	}
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}
	err = db.Table("stat_adsense_payments").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "paid_on"}, {Name: "currency"}},
		DoUpdates: clause.AssignmentColumns([]string{"amount"}),
	}).Create(&rows).Error
	if err != nil {
		return nil, err
	}
	return app.H{"payments": len(rows)}, nil
}

func fetchPayments(ctx context.Context, bobEndpoint string) ([]statmodels.AdSensePayment, bool, error) {
	var got []payment
	err := bobapi.Get(ctx, bobEndpoint, "/adsense/payments", nil, &got)
	var status *bobapi.StatusError
	if errors.As(err, &status) && status.Status == http.StatusNotFound {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	type key struct{ date, currency string }
	index := map[key]int{}
	rows := []statmodels.AdSensePayment{}
	for _, p := range got {
		k := key{p.Date, p.Currency}
		if i, ok := index[k]; ok {
			rows[i].Amount += p.Amount
			continue
		}
		index[k] = len(rows)
		rows = append(rows, statmodels.AdSensePayment{PaidOn: p.Date, Currency: p.Currency, Amount: p.Amount})
	}
	return rows, true, nil
}
