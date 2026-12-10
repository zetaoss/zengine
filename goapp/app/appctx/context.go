package appctx

import (
	"context"
	"fmt"
	"sync"

	"github.com/hibiken/asynq"
	"github.com/zetaoss/zengine/goapp/app/config"
	"github.com/zetaoss/zengine/goapp/app/database"
	"github.com/zetaoss/zengine/goapp/app/taskctx"

	"gorm.io/gorm"
)

type AppContext struct {
	Cfg          *config.Config
	TaskEnqueuer taskctx.Enqueuer
	dbMu         sync.Mutex
	db           *gorm.DB
}

func NewAppContext(cfg *config.Config) (*AppContext, error) {
	return &AppContext{
		Cfg: cfg,
	}, nil
}

func (c *AppContext) Config() *config.Config {
	return c.Cfg
}

func (c *AppContext) EnqueueTask(ctx context.Context, task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	if c.TaskEnqueuer == nil {
		return nil, fmt.Errorf("task enqueuer is not configured")
	}
	return c.TaskEnqueuer.EnqueueContext(ctx, task, opts...)
}

// GetDB opens the database on first use and keeps the connection pool. A failed open is not kept: a process
// that starts before the database is up (a node restart) would otherwise return the same dial error forever.
func (c *AppContext) GetDB() (*gorm.DB, error) {
	c.dbMu.Lock()
	defer c.dbMu.Unlock()
	if c.db != nil {
		return c.db, nil
	}
	if c.Cfg == nil {
		return nil, gorm.ErrInvalidDB
	}
	db, err := database.Open(c.Cfg)
	if err != nil {
		return nil, err
	}
	c.db = db
	return db, nil
}
