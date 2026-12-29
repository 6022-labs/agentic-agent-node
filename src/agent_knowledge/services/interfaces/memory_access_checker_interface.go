package interfaces

import "context"

// MemoryAccessCheckerInterface says whether a caller reaches every caller's conversations, not only their own.
type MemoryAccessCheckerInterface interface {
	CanReadAll(ctx context.Context, callerId string) (bool, error)
	CanWriteAll(ctx context.Context, callerId string) (bool, error)
}
