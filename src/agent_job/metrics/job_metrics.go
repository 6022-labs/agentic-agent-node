package metrics

import (
	"context"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
)

const meterName = "agentic_runtime_job"

type JobMetrics struct {
	daemonTickCounter  metric.Int64Counter
	jobFinishedCounter metric.Int64Counter
}

func NewJobMetrics() *JobMetrics {
	noopMeter := noop.NewMeterProvider().Meter(meterName)
	meter := otel.GetMeterProvider().Meter(meterName)

	daemonTickCounter, err := meter.Int64Counter(
		"job.daemon.tick",
		metric.WithDescription("Processor daemon ticks, by outcome"),
		metric.WithUnit("{tick}"),
	)
	if err != nil {
		daemonTickCounter, _ = noopMeter.Int64Counter("job.daemon.tick")
	}

	jobFinishedCounter, err := meter.Int64Counter(
		"job.finished",
		metric.WithDescription("Jobs the processor stopped running, by kind and outcome"),
		metric.WithUnit("{job}"),
	)
	if err != nil {
		jobFinishedCounter, _ = noopMeter.Int64Counter("job.finished")
	}

	return &JobMetrics{
		daemonTickCounter:  daemonTickCounter,
		jobFinishedCounter: jobFinishedCounter,
	}
}

func (m *JobMetrics) RecordDaemonTick(ctx context.Context, outcome string) {
	m.daemonTickCounter.Add(ctx, 1, metric.WithAttributes(attribute.String("outcome", outcome)))
}

func (m *JobMetrics) RecordJobFinished(ctx context.Context, kind enums.JobKind, outcome string) {
	m.jobFinishedCounter.Add(ctx, 1, metric.WithAttributes(
		attribute.String("kind", string(kind)),
		attribute.String("outcome", outcome),
	))
}
