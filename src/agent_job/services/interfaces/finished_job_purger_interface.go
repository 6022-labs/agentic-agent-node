package interfaces

import "context"

// FinishedJobPurgerInterface deletes the jobs finished longer ago than the retention.
type FinishedJobPurgerInterface interface {
	PurgeFinishedJobs(ctx context.Context) error
}
