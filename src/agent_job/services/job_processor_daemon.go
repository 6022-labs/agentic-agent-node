package services

import (
	"context"
	"sync"
	"time"

	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_job/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/settings"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"go.uber.org/zap"
)

const (
	// minTickInterval is the interval an idle daemon starts from.
	minTickInterval    = time.Second
	tickIntervalGrowth = 4
	jobClaimTimeout    = 5 * time.Second
	// Two renewals may fail before the lease is lost.
	leaseRenewalsPerDuration = 3
	// maxLeaseSafetyMargin covers the stored lease being rounded down to the second.
	maxLeaseSafetyMargin = time.Second
)

// JobProcessorDaemon claims due jobs and keeps their leases while the processor runs them; every replica runs one.
type JobProcessorDaemon struct {
	cancel       context.CancelFunc
	startOnce    sync.Once
	stopOnce     sync.Once
	loopWg       sync.WaitGroup
	processingWg sync.WaitGroup
	// slots holds one token per job in flight.
	slots chan struct{}

	logger                *zap.Logger
	jobMetrics            metrics_interfaces.JobMetricsInterface
	jobProcessingSettings *settings.JobProcessingSettings
	jobProcessor          interfaces.JobProcessorInterface
	jobRepository         repositories.JobRepositoryInterface
	jobAnnouncer          interfaces.JobAnnouncerInterface
}

func NewJobProcessorDaemon(
	logger *zap.Logger,
	jobMetrics metrics_interfaces.JobMetricsInterface,
	jobProcessingSettings *settings.JobProcessingSettings,
	jobProcessor interfaces.JobProcessorInterface,
	jobRepository repositories.JobRepositoryInterface,
	jobAnnouncer interfaces.JobAnnouncerInterface,
) *JobProcessorDaemon {
	return &JobProcessorDaemon{
		slots: make(chan struct{}, max(jobProcessingSettings.MaxConcurrentJobs, 1)),

		logger:                logger,
		jobMetrics:            jobMetrics,
		jobProcessingSettings: jobProcessingSettings,
		jobProcessor:          jobProcessor,
		jobRepository:         jobRepository,
		jobAnnouncer:          jobAnnouncer,
	}
}

func (d *JobProcessorDaemon) Start(ctx context.Context) {
	d.startOnce.Do(func() {
		if len(d.jobProcessor.Kinds()) == 0 {
			d.logger.Info("No job handler registered, job processor daemon not started")
			return
		}
		loopCtx, cancel := context.WithCancel(ctx)
		d.cancel = cancel

		d.logger.Info("Starting job processor daemon", zap.Any("kinds", d.jobProcessor.Kinds()))
		d.loopWg.Add(1)
		go d.runLoop(loopCtx)
	})
}

func (d *JobProcessorDaemon) Stop() {
	d.stopOnce.Do(func() {
		if d.cancel == nil {
			return
		}
		d.logger.Info("Stopping job processor daemon")
		d.cancel()
		d.loopWg.Wait()
		d.processingWg.Wait()
		d.logger.Info("Job processor daemon stopped cleanly")
	})
}

// Tick claims the due jobs and returns its outcome.
func (d *JobProcessorDaemon) Tick(ctx context.Context) string {
	claimed := 0
	outcome := d.claimUntilDone(ctx, &claimed)
	if claimed > 0 && outcome != metrics_interfaces.DaemonTickOutcomeFailed {
		outcome = metrics_interfaces.DaemonTickOutcomeProcessed
	}
	d.jobMetrics.RecordDaemonTick(ctx, outcome)
	return outcome
}

// WaitForInFlight waits for the jobs Tick started, for tests.
func (d *JobProcessorDaemon) WaitForInFlight() {
	d.processingWg.Wait()
}

func (d *JobProcessorDaemon) runLoop(ctx context.Context) {
	defer d.loopWg.Done()
	interval := minTickInterval
	timer := time.NewTimer(interval)
	defer timer.Stop()

	for {
		announced := false
		select {
		case <-ctx.Done():
		case <-d.jobAnnouncer.Announced():
			announced = true
		case <-timer.C:
		}
		// Stop and a tick may be ready together; a stopped daemon must not tick.
		if ctx.Err() != nil {
			d.logger.Info("Shutting down job processor daemon")
			return
		}

		interval = d.nextInterval(interval, d.Tick(ctx), announced)
		timer.Reset(interval)
	}
}

// nextInterval grows while idle: constant polling would keep a host that sleeps without outbound traffic awake.
func (d *JobProcessorDaemon) nextInterval(current time.Duration, outcome string, announced bool) time.Duration {
	// An announced job may not be committed yet, so an idle tick right after one proves nothing.
	if announced || outcome != metrics_interfaces.DaemonTickOutcomeIdle {
		return minTickInterval
	}
	return min(tickIntervalGrowth*current, d.jobProcessingSettings.MaxTickInterval)
}

// claimUntilDone fills every free slot, so a backlog drains faster than one job per tick, and returns why it stopped.
func (d *JobProcessorDaemon) claimUntilDone(ctx context.Context, claimed *int) string {
	for ctx.Err() == nil {
		select {
		case d.slots <- struct{}{}:
		default:
			return metrics_interfaces.DaemonTickOutcomeSaturated
		}

		// Taken before the claim, so the local lease ends first.
		claimedAt := time.Now()
		job, err := d.claimNext(ctx)
		if err != nil {
			<-d.slots
			d.logger.Error("Failed to claim the next job", zap.Error(err))
			return metrics_interfaces.DaemonTickOutcomeFailed
		}
		if job == nil {
			<-d.slots
			return metrics_interfaces.DaemonTickOutcomeIdle
		}

		*claimed++
		d.processingWg.Add(1)
		go d.processJob(ctx, job, claimedAt)
	}
	return metrics_interfaces.DaemonTickOutcomeIdle
}

// claimNext ignores Stop: a claim committed but never read would hold its job until it expires.
func (d *JobProcessorDaemon) claimNext(ctx context.Context) (*models.Job, error) {
	claimCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), jobClaimTimeout)
	defer cancel()
	return d.jobRepository.ClaimNext(claimCtx, d.jobProcessor.Kinds(), d.jobProcessingSettings.LeaseDuration)
}

func (d *JobProcessorDaemon) processJob(ctx context.Context, job *models.Job, claimedAt time.Time) {
	defer d.processingWg.Done()
	defer func() {
		<-d.slots
		// The job may have been requeued, or others may have waited for the slot.
		d.jobAnnouncer.Announce()
	}()

	// The lease is renewed until the processor returns, even after a cancel or Stop.
	jobCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	leaseWg := &sync.WaitGroup{}
	defer leaseWg.Wait()
	leaseCtx, stopLease := context.WithCancel(context.WithoutCancel(ctx))
	defer stopLease()
	leaseWg.Go(func() { d.keepLease(leaseCtx, cancel, job, claimedAt) })

	if err := d.jobProcessor.ProcessJob(jobCtx, job); err != nil {
		d.logger.Error("Failed to process job", d.jobLogFields(job, zap.Error(err))...)
	}
}

// keepLease ends the job's ctx, with the reason as its cause, when the lease is lost or a cancel is requested.
func (d *JobProcessorDaemon) keepLease(
	ctx context.Context,
	cancelJob context.CancelCauseFunc,
	job *models.Job,
	claimedAt time.Time,
) {
	leaseDuration := d.jobProcessingSettings.LeaseDuration
	localLease := leaseDuration - min(maxLeaseSafetyMargin, leaseDuration/10)
	expiry := time.AfterFunc(localLease-time.Since(claimedAt), func() { cancelJob(apperrors.ErrJobLeaseLost) })
	defer expiry.Stop()
	ticker := time.NewTicker(leaseDuration / leaseRenewalsPerDuration)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		renewedAt := time.Now()
		current, err := d.jobRepository.RenewLease(ctx, job, leaseDuration)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			d.logger.Warn("Failed to renew job lease", d.jobLogFields(job, zap.Error(err))...)
		case current == nil:
			cancelJob(apperrors.ErrJobLeaseLost)
			return
		default:
			if current.CancelRequested {
				cancelJob(apperrors.ErrJobCancelRequested)
			}
			expiry.Reset(localLease - time.Since(renewedAt))
		}
	}
}

func (d *JobProcessorDaemon) jobLogFields(job *models.Job, extra ...zap.Field) []zap.Field {
	fields := []zap.Field{
		zap.String("jobId", job.Id),
		zap.String("jobKind", string(job.Kind)),
		zap.Int("jobAttempts", job.Attempts),
	}
	return append(fields, extra...)
}
