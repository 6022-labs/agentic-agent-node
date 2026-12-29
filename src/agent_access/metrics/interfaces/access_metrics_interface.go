package interfaces

import "context"

// AccessMetricsInterface records how access checks end.
type AccessMetricsInterface interface {
	RecordAccessGranted(ctx context.Context)
	RecordAccessDenied(ctx context.Context)
	RecordAccessFailed(ctx context.Context)
}
