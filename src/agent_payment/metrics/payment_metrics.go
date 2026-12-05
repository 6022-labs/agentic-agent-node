package metrics

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
)

const meterName = "agentic_runtime_payment"

type PaymentMetrics struct {
	settlementCounter metric.Int64Counter
}

func NewPaymentMetrics() *PaymentMetrics {
	settlementCounter, err := otel.GetMeterProvider().Meter(meterName).Int64Counter(
		"payment.settlement",
		metric.WithDescription("Number of received payments verified, settled or rejected"),
	)
	if err != nil {
		settlementCounter, _ = noop.NewMeterProvider().Meter(meterName).Int64Counter("payment.settlement")
	}
	return &PaymentMetrics{settlementCounter: settlementCounter}
}

func (m *PaymentMetrics) RecordVerified(ctx context.Context, network string) {
	m.record(ctx, "verified", network)
}

func (m *PaymentMetrics) RecordSettled(ctx context.Context, network string) {
	m.record(ctx, "settled", network)
}

func (m *PaymentMetrics) RecordRejected(ctx context.Context, network string) {
	m.record(ctx, "rejected", network)
}

func (m *PaymentMetrics) record(ctx context.Context, outcome, network string) {
	m.settlementCounter.Add(ctx, 1, metric.WithAttributes(
		attribute.String("outcome", outcome),
		attribute.String("payment.network", network),
		// This side is paid; the orchestrator records the paying side of the same transaction.
		attribute.String("payment.direction", "inbound"),
	))
}
