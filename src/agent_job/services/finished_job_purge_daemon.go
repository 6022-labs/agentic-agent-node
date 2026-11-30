package services

import (
	"context"
	"sync"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/settings"
	"go.uber.org/zap"
)

// FinishedJobPurgeDaemon runs the finished job purge on an interval; replicas may overlap safely.
type FinishedJobPurgeDaemon struct {
	ctx       context.Context
	cancel    context.CancelFunc
	startOnce sync.Once
	stopOnce  sync.Once
	loopWg    sync.WaitGroup

	logger                *zap.Logger
	finishedJobPurger     interfaces.FinishedJobPurgerInterface
	jobProcessingSettings *settings.JobProcessingSettings
}

func NewFinishedJobPurgeDaemon(
	logger *zap.Logger,
	finishedJobPurger interfaces.FinishedJobPurgerInterface,
	jobProcessingSettings *settings.JobProcessingSettings,
) *FinishedJobPurgeDaemon {
	return &FinishedJobPurgeDaemon{
		logger:                logger,
		finishedJobPurger:     finishedJobPurger,
		jobProcessingSettings: jobProcessingSettings,
	}
}

func (d *FinishedJobPurgeDaemon) Start(ctx context.Context) {
	d.startOnce.Do(func() {
		d.ctx, d.cancel = context.WithCancel(ctx)
		d.logger.Info("Starting finished job purge")
		d.loopWg.Add(1)
		go d.runLoop()
	})
}

func (d *FinishedJobPurgeDaemon) Stop() {
	d.stopOnce.Do(func() {
		d.logger.Info("Stopping finished job purge")
		if d.cancel != nil {
			d.cancel()
		}
		d.loopWg.Wait()
		d.logger.Info("Finished job purge stopped")
	})
}

func (d *FinishedJobPurgeDaemon) Tick(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	if err := d.finishedJobPurger.PurgeFinishedJobs(ctx); err != nil && ctx.Err() == nil {
		d.logger.Error("Failed to purge finished jobs", zap.Error(err))
	}
}

func (d *FinishedJobPurgeDaemon) runLoop() {
	defer d.loopWg.Done()
	ticker := time.NewTicker(d.jobProcessingSettings.PurgeInterval)
	defer ticker.Stop()

	d.Tick(d.ctx)
	for {
		select {
		case <-d.ctx.Done():
			return
		case <-ticker.C:
			d.Tick(d.ctx)
		}
	}
}
