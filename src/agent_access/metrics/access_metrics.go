package metrics

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
)

const meterName = "agentic_runtime_access"

type AccessMetrics struct {
	counter metric.Int64Counter
}

func NewAccessMetrics() *AccessMetrics {
	counter, err := otel.GetMeterProvider().Meter(meterName).Int64Counter(
		"access.resolution",
		metric.WithDescription("Number of access checks"),
	)
	if err != nil {
		counter, _ = noop.NewMeterProvider().Meter(meterName).Int64Counter("access.resolution")
	}
	return &AccessMetrics{counter: counter}
}

func (m *AccessMetrics) RecordAccessGranted(ctx context.Context) {
	m.counter.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", "granted")))
}

func (m *AccessMetrics) RecordAccessDenied(ctx context.Context) {
	m.counter.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", "denied")))
}

func (m *AccessMetrics) RecordAccessFailed(ctx context.Context) {
	m.counter.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", "failure")))
}
