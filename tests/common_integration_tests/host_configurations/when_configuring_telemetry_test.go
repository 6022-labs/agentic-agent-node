package host_configurations_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/host_configurations"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	metricapi "go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

type collectorRequest struct {
	path          string
	authorization string
	body          string
}

type WhenConfiguringTelemetryTestingSuite struct {
	collector  *httptest.Server
	requestsMu sync.Mutex
	requests   []collectorRequest
	container  *dig.Container
}

func WhenConfiguringTelemetryBeforeEach(configuration map[string]any) *WhenConfiguringTelemetryTestingSuite {
	suite := &WhenConfiguringTelemetryTestingSuite{}
	suite.collector = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		suite.requestsMu.Lock()
		suite.requests = append(suite.requests, collectorRequest{
			path:          r.URL.Path,
			authorization: r.Header.Get("Authorization"),
			body:          string(body),
		})
		suite.requestsMu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))

	configuration["telemetry.endpoint"] = strings.TrimPrefix(suite.collector.URL, "http://")
	k := koanf.New(".")
	_ = k.Load(confmap.Provider(configuration, "."), nil)

	suite.container = dig.New()
	_ = suite.container.Provide(func() *zap.Logger { return zap.NewNop() })
	_ = suite.container.Provide(func() *koanf.Koanf { return k })

	return suite
}

func WhenConfiguringTelemetryAfterEach(suite *WhenConfiguringTelemetryTestingSuite) {
	suite.collector.Close()
}

func (s *WhenConfiguringTelemetryTestingSuite) requestsTo(path string) []collectorRequest {
	s.requestsMu.Lock()
	defer s.requestsMu.Unlock()

	var matching []collectorRequest
	for _, request := range s.requests {
		if request.path == path {
			matching = append(matching, request)
		}
	}
	return matching
}

// ConfigureTelemetry sets the global OTel providers, so these tests never run in parallel.
func TestWhenConfiguringTelemetry(t *testing.T) {
	configuration := func() map[string]any {
		return map[string]any{
			"telemetry.enabled":     true,
			"telemetry.protocol":    "http",
			"telemetry.insecure":    true,
			"telemetry.instance_id": "node-1",
			"telemetry.environment": "test",
			"telemetry.auth_token":  "collector-token",
		}
	}

	t.Run("Given the http protocol with an auth token", func(t *testing.T) {
		t.Run("Should export spans to the traces path with the authorization header", func(t *testing.T) {
			suite := WhenConfiguringTelemetryBeforeEach(configuration())
			defer WhenConfiguringTelemetryAfterEach(suite)

			ctx := context.Background()
			shutdown := host_configurations.ConfigureTelemetry(suite.container, "test-service")
			defer func() { _ = shutdown(ctx) }()

			_, span := otel.Tracer("test").Start(ctx, "test-span")
			span.End()

			tracerProvider, ok := otel.GetTracerProvider().(interface{ ForceFlush(context.Context) error })
			require.True(t, ok)
			require.NoError(t, tracerProvider.ForceFlush(ctx))

			requests := suite.requestsTo("/v1/traces")
			require.NotEmpty(t, requests)
			assert.Equal(t, "Bearer collector-token", requests[0].authorization)
		})
	})

	t.Run("Given an instance id alias", func(t *testing.T) {
		t.Run("Should also send the instance id under the alias", func(t *testing.T) {
			suite := WhenConfiguringTelemetryBeforeEach(configuration())
			defer WhenConfiguringTelemetryAfterEach(suite)

			ctx := context.Background()
			shutdown := host_configurations.ConfigureTelemetry(
				suite.container,
				"test-service",
				host_configurations.WithInstanceIdAlias("test.alias.id"),
			)

			_, span := otel.Tracer("test").Start(ctx, "test-span")
			span.End()
			require.NoError(t, shutdown(ctx))

			requests := suite.requestsTo("/v1/traces")
			require.NotEmpty(t, requests)
			// Protobuf writes the attribute as its key, then the value's 4 bytes of tags and lengths, then the value.
			assert.Regexp(t, `(?s)test\.alias\.id.{4}node-1`, requests[0].body)
		})
	})

	t.Run("Given a span processor", func(t *testing.T) {
		t.Run("Should hand it the spans", func(t *testing.T) {
			suite := WhenConfiguringTelemetryBeforeEach(configuration())
			defer WhenConfiguringTelemetryAfterEach(suite)

			ctx := context.Background()
			spanRecorder := tracetest.NewSpanRecorder()
			shutdown := host_configurations.ConfigureTelemetry(
				suite.container,
				"test-service",
				host_configurations.WithSpanProcessor(spanRecorder),
			)
			defer func() { _ = shutdown(ctx) }()

			_, span := otel.Tracer("test").Start(ctx, "test-span")
			span.End()

			require.Len(t, spanRecorder.Ended(), 1)
			assert.Equal(t, "test-span", spanRecorder.Ended()[0].Name())
		})
	})

	t.Run("Given a meter provider wrapper", func(t *testing.T) {
		t.Run("Should use the wrapped meter provider", func(t *testing.T) {
			suite := WhenConfiguringTelemetryBeforeEach(configuration())
			defer WhenConfiguringTelemetryAfterEach(suite)

			wrapped := struct{ noop.MeterProvider }{}
			shutdown := host_configurations.ConfigureTelemetry(
				suite.container,
				"test-service",
				host_configurations.WithMeterProviderWrapper(
					func(metricapi.MeterProvider) metricapi.MeterProvider { return wrapped },
				),
			)
			defer func() { _ = shutdown(context.Background()) }()

			assert.Equal(t, wrapped, otel.GetMeterProvider())
		})
	})
}
