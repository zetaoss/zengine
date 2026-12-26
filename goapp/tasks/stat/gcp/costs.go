package gcp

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

type CostsTask struct{}

func NewCostsTask() *CostsTask { return &CostsTask{} }

func (j *CostsTask) Execute(ctx context.Context, taskCtx taskctx.Context, _ any) (app.H, error) {
	rows, enabled, err := fetchCosts(ctx, taskCtx.Config().API.BobEndpoint)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return app.H{"disabled": true}, nil
	}
	if len(rows) == 0 {
		return app.H{"months": 0}, nil
	}
	db, err := taskCtx.GetDB()
	if err != nil {
		return nil, err
	}
	err = db.Table("stat_gcp_costs").Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "month"}, {Name: "currency"}},
		DoUpdates: clause.AssignmentColumns([]string{"cost"}),
	}).Create(&rows).Error
	if err != nil {
		return nil, err
	}
	return app.H{"months": len(rows)}, nil
}

func fetchCosts(ctx context.Context, bobEndpoint string) ([]statmodels.GCPCost, bool, error) {
	var rows []statmodels.GCPCost
	err := bobapi.Get(ctx, bobEndpoint, "/gcp/costs", nil, &rows)
	var status *bobapi.StatusError
	if errors.As(err, &status) && status.Status == http.StatusNotFound {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return rows, true, nil
}
