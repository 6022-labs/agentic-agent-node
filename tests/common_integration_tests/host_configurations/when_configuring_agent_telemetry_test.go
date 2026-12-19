package host_configurations_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/host_configurations"
	"github.com/6022-labs/agentic-agent-node/src/common/observability"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
)

// ConfigureTelemetry sets the global OTel providers, so these tests never run in parallel.
func TestWhenConfiguringAgentTelemetry(t *testing.T) {
	configuration := func() map[string]any {
		return map[string]any{
			"telemetry.enabled":     true,
			"telemetry.protocol":    "http",
			"telemetry.insecure":    true,
			"telemetry.instance_id": "node-1",
			"telemetry.environment": "test",
		}
	}

	t.Run("Given a context carrying an agent identity", func(t *testing.T) {
		agentContext := observability.ContextWithAgentIdentity(
			context.Background(),
			observability.AgentIdentity{EnsDomain: "myagent.6022.eth"},
		)

		t.Run("Should send the node id with the spans", func(t *testing.T) {
			suite := WhenConfiguringTelemetryBeforeEach(configuration())
			defer WhenConfiguringTelemetryAfterEach(suite)

			shutdown := host_configurations.ConfigureTelemetry(
				suite.container, "test-service", host_configurations.AgentTelemetryOptions()...,
			)
			_, span := otel.Tracer("test").Start(agentContext, "test-span")
			span.End()
			require.NoError(t, shutdown(context.Background()))

			requests := suite.requestsTo("/v1/traces")
			require.NotEmpty(t, requests)
			assert.Contains(t, requests[0].body, "agent.node.id")
		})

		t.Run("Should send the agent ENS domain with the spans", func(t *testing.T) {
			suite := WhenConfiguringTelemetryBeforeEach(configuration())
			defer WhenConfiguringTelemetryAfterEach(suite)

			shutdown := host_configurations.ConfigureTelemetry(
				suite.container, "test-service", host_configurations.AgentTelemetryOptions()...,
			)
			_, span := otel.Tracer("test").Start(agentContext, "test-span")
			span.End()
			require.NoError(t, shutdown(context.Background()))

			requests := suite.requestsTo("/v1/traces")
			require.NotEmpty(t, requests)
			assert.Contains(t, requests[0].body, "myagent.6022.eth")
		})

		t.Run("Should send the agent ENS domain with the metrics", func(t *testing.T) {
			suite := WhenConfiguringTelemetryBeforeEach(configuration())
			defer WhenConfiguringTelemetryAfterEach(suite)

			shutdown := host_configurations.ConfigureTelemetry(
				suite.container, "test-service", host_configurations.AgentTelemetryOptions()...,
			)
			counter, err := otel.Meter("test").Int64Counter("test.counter")
			require.NoError(t, err)
			counter.Add(agentContext, 1)
			require.NoError(t, shutdown(context.Background()))

			requests := suite.requestsTo("/v1/metrics")
			require.NotEmpty(t, requests)
			assert.Contains(t, requests[0].body, "myagent.6022.eth")
		})
	})
}
