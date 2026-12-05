package interfaces

import "context"

// PaymentMetricsInterface records the outcome of each received payment the runtime verifies or settles.
type PaymentMetricsInterface interface {
	RecordVerified(ctx context.Context, network string)
	RecordSettled(ctx context.Context, network string)
	// RecordRejected counts a payment the facilitator refused, at verify or at settle.
	RecordRejected(ctx context.Context, network string)
}
