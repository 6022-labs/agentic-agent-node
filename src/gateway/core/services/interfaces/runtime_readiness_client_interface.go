package interfaces

import "context"

// RuntimeReadinessClientInterface tells whether the runtime serves requests yet.
type RuntimeReadinessClientInterface interface {
	// Check fails with an UnavailableError until the runtime has finished its bootstrap.
	Check(ctx context.Context) error
}
