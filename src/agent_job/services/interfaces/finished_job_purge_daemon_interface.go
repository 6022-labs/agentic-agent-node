package interfaces

import "context"

// FinishedJobPurgeDaemonInterface periodically deletes the jobs finished longer ago than the retention.
type FinishedJobPurgeDaemonInterface interface {
	Start(ctx context.Context)
	// Stop waits for a purge in flight before returning.
	Stop()
	Tick(ctx context.Context)
}
