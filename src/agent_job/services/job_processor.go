package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_job/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/settings"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

const (
	jobStoreTimeout = 5 * time.Second
	maxErrorLength  = 1024
)

var errHandlerPanics = errors.New("job handler panicked")

// JobProcessor runs a claimed job with its kind's handler and stores the outcome.
type JobProcessor struct {
	logger                *zap.Logger
	jobMetrics            metrics_interfaces.JobMetricsInterface
	jobProcessingSettings *settings.JobProcessingSettings
	jobRepository         repositories.JobRepositoryInterface
	handlers              map[enums.JobKind]interfaces.JobHandlerInterface
	kinds                 []enums.JobKind
}

type NewJobProcessorParams struct {
	dig.In

	Logger                *zap.Logger
	JobMetrics            metrics_interfaces.JobMetricsInterface
	JobProcessingSettings *settings.JobProcessingSettings
	JobRepository         repositories.JobRepositoryInterface
	JobHandlers           []interfaces.JobHandlerInterface `group:"job_handlers"`
}

func NewJobProcessor(params NewJobProcessorParams) *JobProcessor {
	handlers := make(map[enums.JobKind]interfaces.JobHandlerInterface, len(params.JobHandlers))
	kinds := make([]enums.JobKind, 0, len(params.JobHandlers))
	for _, handler := range params.JobHandlers {
		if _, taken := handlers[handler.Kind()]; taken {
			panic(fmt.Sprintf("two job handlers for kind %q", handler.Kind()))
		}
		handlers[handler.Kind()] = handler
		kinds = append(kinds, handler.Kind())
	}

	return &JobProcessor{
		logger:                params.Logger,
		jobMetrics:            params.JobMetrics,
		jobProcessingSettings: params.JobProcessingSettings,
		jobRepository:         params.JobRepository,
		handlers:              handlers,
		kinds:                 kinds,
	}
}

func (p *JobProcessor) Kinds() []enums.JobKind {
	return p.kinds
}

func (p *JobProcessor) ProcessJob(ctx context.Context, job *models.Job) error {
	switch {
	case job.Result != nil:
		// An earlier attempt saved its result before losing the job: rerunning could repeat a side effect.
		return p.finish(ctx, job, enums.JobStateCompleted, job.Result, nil, metrics_interfaces.JobOutcomeCompleted)
	case ctx.Err() != nil:
		// Claimed as the replica stopped: hand it back rather than start it.
		return p.requeue(ctx, job)
	case job.CancelRequested:
		return p.finish(ctx, job, enums.JobStateCanceled, nil, nil, metrics_interfaces.JobOutcomeCanceled)
	case job.Attempts > p.jobProcessingSettings.MaxAttempts:
		message := fmt.Sprintf("gave up after %d attempts", p.jobProcessingSettings.MaxAttempts)
		return p.finish(ctx, job, enums.JobStateFailed, nil, &message, metrics_interfaces.JobOutcomeAbandoned)
	}

	result, err := p.handle(ctx, job)
	cause := context.Cause(ctx)
	// A result is kept; Finish refuses it if another replica took the lease.
	switch {
	case err == nil:
		return p.finish(ctx, job, enums.JobStateCompleted, &result, nil, metrics_interfaces.JobOutcomeCompleted)
	case errors.Is(cause, apperrors.ErrJobLeaseLost):
		p.logger.Warn("Lost job lease", p.jobLogFields(job)...)
		// Renewals may only have failed: hand back instead of waiting for expiry.
		return p.requeue(ctx, job)
	case errors.Is(cause, apperrors.ErrJobCancelRequested):
		return p.finish(ctx, job, enums.JobStateCanceled, nil, nil, metrics_interfaces.JobOutcomeCanceled)
	case ctx.Err() != nil:
		return p.requeue(ctx, job)
	default:
		message := p.truncate(err.Error())
		p.logger.Warn("Job failed", p.jobLogFields(job, zap.Error(err))...)
		return p.finish(ctx, job, enums.JobStateFailed, nil, &message, metrics_interfaces.JobOutcomeFailed)
	}
}

// handle turns a handler panic into a failed job.
func (p *JobProcessor) handle(ctx context.Context, job *models.Job) (result string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			p.logger.Error("Job handler panicked",
				p.jobLogFields(job, zap.Any("panic", recovered), zap.Stack("stack"))...,
			)
			err = errHandlerPanics
		}
	}()
	return p.handlers[job.Kind].Handle(ctx, job)
}

func (p *JobProcessor) finish(
	ctx context.Context,
	job *models.Job,
	state enums.JobState,
	result *string,
	message *string,
	outcome string,
) error {
	job.State, job.Result, job.Error = state, result, message

	// The replica may be stopping, but the outcome must still be stored.
	storeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), jobStoreTimeout)
	defer cancel()
	held, err := p.jobRepository.Finish(storeCtx, job)
	switch {
	case err != nil:
		p.jobMetrics.RecordJobFinished(storeCtx, job.Kind, metrics_interfaces.JobOutcomeNotRecorded)
		return fmt.Errorf("failed to store the job's outcome: %w", err)
	case !held:
		p.logger.Warn("Lost job lease before storing its outcome", p.jobLogFields(job)...)
		outcome = metrics_interfaces.JobOutcomeLeaseLost
	}
	p.jobMetrics.RecordJobFinished(storeCtx, job.Kind, outcome)
	return nil
}

func (p *JobProcessor) requeue(ctx context.Context, job *models.Job) error {
	storeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), jobStoreTimeout)
	defer cancel()
	outcome := metrics_interfaces.JobOutcomeRequeued
	held, err := p.jobRepository.Requeue(storeCtx, job)
	switch {
	case err != nil:
		p.jobMetrics.RecordJobFinished(storeCtx, job.Kind, metrics_interfaces.JobOutcomeNotRecorded)
		return fmt.Errorf("failed to requeue the job: %w", err)
	case !held:
		p.logger.Warn("Lost job lease before requeuing it", p.jobLogFields(job)...)
		outcome = metrics_interfaces.JobOutcomeLeaseLost
	}
	p.jobMetrics.RecordJobFinished(storeCtx, job.Kind, outcome)
	return nil
}

func (p *JobProcessor) truncate(message string) string {
	if len(message) <= maxErrorLength {
		return message
	}
	// A cut rune is invalid UTF-8, which postgres refuses.
	return strings.ToValidUTF8(message[:maxErrorLength], "")
}

func (p *JobProcessor) jobLogFields(job *models.Job, extra ...zap.Field) []zap.Field {
	fields := []zap.Field{
		zap.String("jobId", job.Id),
		zap.String("jobKind", string(job.Kind)),
		zap.Int("jobAttempts", job.Attempts),
	}
	return append(fields, extra...)
}
