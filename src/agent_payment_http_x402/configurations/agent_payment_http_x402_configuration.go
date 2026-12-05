package configurations

import (
	"net/http"
	"time"

	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/clients"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment_http_x402/services"
	common_metrics "github.com/6022-labs/agentic-agent-node/src/common/metrics"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.uber.org/dig"
)

// facilitatorHttpTimeout bounds /settle, which blocks until the payment transaction lands on-chain.
const facilitatorHttpTimeout = 75 * time.Second

func AddAgentPaymentHttpX402Configuration(container *dig.Container) {
	if err := container.Provide(
		func() *http.Client {
			return &http.Client{
				Timeout: facilitatorHttpTimeout,
				Transport: otelhttp.NewTransport(common_metrics.NewHttpMetricsRoundTripper(
					http.DefaultTransport,
					common_metrics.NewExternalHttpMetrics("agentic_runtime_http_x402"),
				),
					otelhttp.WithMeterProvider(metricnoop.NewMeterProvider()),
				),
			}
		},
		dig.Name("x402-facilitator-http-client"),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		clients.NewFacilitatorClientFactory,
		dig.As(new(clients.FacilitatorClientFactoryInterface)),
	); err != nil {
		panic(err)
	}
	if err := container.Provide(
		services.NewX402FacilitatorRequester,
		dig.As(new(payment_interfaces.X402FacilitatorRequesterInterface)),
	); err != nil {
		panic(err)
	}
}
