package repositories

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
)

// JobOwnerFilter selects one owner's jobs of a kind; ConversationId and State narrow it when set.
type JobOwnerFilter struct {
	Kind           enums.JobKind
	OwnerId        string
	ConversationId *string
	State          *enums.JobState
}

// JobRepositoryInterface stores jobs and leases each one to a single replica at a time.
type JobRepositoryInterface interface {
	Create(ctx context.Context, job *models.Job) error
	// CreateOnce returns the job already stored under the same Id instead of creating a second one.
	CreateOnce(ctx context.Context, job *models.Job) (*models.Job, error)
	GetById(ctx context.Context, id string) (*models.Job, error)
	// GetByOwner is GetById limited to the jobs ownerId owns.
	GetByOwner(ctx context.Context, id string, ownerId string) (*models.Job, error)
	// ListByOwner pages the filter's jobs newest first.
	ListByOwner(ctx context.Context, filter *JobOwnerFilter, offset int, limit int) ([]models.Job, error)
	CountByOwner(ctx context.Context, filter *JobOwnerFilter) (int64, error)
	// ClaimNext leases the oldest due job of kinds, nil when none; an expired lease is claimable again.
	ClaimNext(ctx context.Context, kinds []enums.JobKind, leaseDuration time.Duration) (*models.Job, error)
	// RenewLease returns the job's current row, nil when the lease was lost.
	RenewLease(ctx context.Context, job *models.Job, leaseDuration time.Duration) (*models.Job, error)
	// SaveResult stores the result ahead of Finish, so a rerun completes with it; false when the lease was lost.
	SaveResult(ctx context.Context, job *models.Job) (bool, error)
	// Finish stores the outcome and frees the job; false when the lease was lost.
	Finish(ctx context.Context, job *models.Job) (bool, error)
	// Requeue frees the job without counting the attempt; false when the lease was lost.
	Requeue(ctx context.Context, job *models.Job) (bool, error)
	// RequestCancel cancels a queued job or flags a running one; false when unknown, completed or failed.
	RequestCancel(ctx context.Context, id string) (bool, error)
	DeleteFinishedBefore(ctx context.Context, cutoff time.Time) error
}
