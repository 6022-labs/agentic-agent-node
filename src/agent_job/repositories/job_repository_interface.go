package repositories

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
)

// JobRepositoryInterface stores jobs and leases each one to a single replica at a time.
type JobRepositoryInterface interface {
	Create(ctx context.Context, job *models.Job) error
	GetById(ctx context.Context, id string) (*models.Job, error)
	// ClaimNext leases the oldest due job of kinds, nil when none; an expired lease is claimable again.
	ClaimNext(ctx context.Context, kinds []enums.JobKind, leaseDuration time.Duration) (*models.Job, error)
	// RenewLease returns the job's current row, nil when the lease was lost.
	RenewLease(ctx context.Context, job *models.Job, leaseDuration time.Duration) (*models.Job, error)
	// Finish stores the outcome and frees the job; false when the lease was lost.
	Finish(ctx context.Context, job *models.Job) (bool, error)
	// Requeue frees the job without counting the attempt; false when the lease was lost.
	Requeue(ctx context.Context, job *models.Job) (bool, error)
	// RequestCancel cancels a queued job or flags a running one; false when unknown, completed or failed.
	RequestCancel(ctx context.Context, id string) (bool, error)
	DeleteFinishedBefore(ctx context.Context, cutoff time.Time) error
}
