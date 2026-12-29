package scheduler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/zetaoss/zengine/goapp/app/config"
	"github.com/zetaoss/zengine/goapp/app/health"
	appredis "github.com/zetaoss/zengine/goapp/app/redis"
	"github.com/zetaoss/zengine/goapp/worker/registry"

	"github.com/hibiken/asynq"
)

type Scheduler struct {
	scheduler *asynq.Scheduler
	specs     []registry.Spec
}

func New(cfg *config.Config) (*Scheduler, error) {
	conn, err := appredis.AsynqConnOpt(cfg)
	if err != nil {
		return nil, fmt.Errorf("configure asynq redis: %w", err)
	}
	reg := registry.New()
	s := &Scheduler{
		scheduler: asynq.NewScheduler(conn, &asynq.SchedulerOpts{
			Location: cronLocation(),
			PostEnqueueFunc: func(info *asynq.TaskInfo, err error) {
				if errors.Is(err, asynq.ErrDuplicateTask) {
					slog.Info("scheduled task already queued; skipping duplicate", "err", err)
					return
				}
				if err != nil {
					slog.Error("scheduled task enqueue failed", "err", err)
				}
			},
		}),
		specs: reg.AllSpecs(),
	}
	if err := s.register(); err != nil {
		return nil, err
	}
	return s, nil
}

func cronLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Seoul")
	if err != nil {
		return time.Local
	}
	return loc
}

func (s *Scheduler) register() error {
	for _, spec := range s.specs {
		if spec.Cron == "" {
			continue
		}
		task, opts, err := registry.NewTask(spec, spec.Input)
		if err != nil {
			return err
		}
		if _, err = s.scheduler.Register(spec.Cron, task, opts...); err != nil {
			return fmt.Errorf("register schedule for %s: %w", spec.Type, err)
		}
	}
	return nil
}

func (s *Scheduler) Run(ctx context.Context) error {
	// Stops the health server also when the start below fails.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if _, err := health.Start(ctx, health.SchedulerAddr, s.Ready); err != nil {
		return fmt.Errorf("start health server: %w", err)
	}
	if err := s.scheduler.Start(); err != nil {
		return err
	}
	<-ctx.Done()
	s.scheduler.Shutdown()
	return nil
}

// Ready reports whether the scheduler reaches redis, where it enqueues tasks.
func (s *Scheduler) Ready(context.Context) error {
	if err := s.scheduler.Ping(); err != nil {
		return fmt.Errorf("redis: %w", err)
	}
	return nil
}
