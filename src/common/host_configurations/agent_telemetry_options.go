package host_configurations

import (
	"github.com/6022-labs/agentic-agent-node/src/common/observability"
	metricapi "go.opentelemetry.io/otel/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// AgentTelemetryOptions tags every signal with the node and the ctx agent identity; both hosts pass them.
func AgentTelemetryOptions() []TelemetryOption {
	return []TelemetryOption{
		// The dashboards filter nodes by this attribute.
		WithInstanceIdAlias("agent.node.id"),
		WithSpanProcessor(observability.NewAgentIdentitySpanProcessor()),
		WithMeterProviderWrapper(observability.NewAgentIdentityMeterProvider),
	}
}

// WithInstanceIdAlias also sends the instance id under another resource attribute.
func WithInstanceIdAlias(attributeName string) TelemetryOption {
	return func(options *telemetryOptions) {
		options.instanceIdAliases = append(options.instanceIdAliases, attributeName)
	}
}

// WithSpanProcessor runs a span processor ahead of the exporting one.
func WithSpanProcessor(spanProcessor sdktrace.SpanProcessor) TelemetryOption {
	return func(options *telemetryOptions) {
		options.spanProcessors = append(options.spanProcessors, spanProcessor)
	}
}

// WithMeterProviderWrapper wraps the global meter provider.
func WithMeterProviderWrapper(wrap func(metricapi.MeterProvider) metricapi.MeterProvider) TelemetryOption {
	return func(options *telemetryOptions) {
		options.meterProviderWrappers = append(options.meterProviderWrappers, wrap)
	}
}
