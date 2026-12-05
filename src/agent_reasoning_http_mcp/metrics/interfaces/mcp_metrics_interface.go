package interfaces

import (
	"context"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
)

// McpMetricsInterface records the OTel MCP-semconv client metric; callers pass the raw outcome, not semconv values.
type McpMetricsInterface interface {
	// RecordToolCall records one tools/call; err is the client's error, nil on success.
	RecordToolCall(
		ctx context.Context,
		mcpConnection *models.MCPConnection,
		toolName string,
		duration time.Duration,
		err error,
		toolReportedError bool,
	)

	// RecordListTools records one tools/list; err is the client's error, nil on success.
	RecordListTools(
		ctx context.Context,
		mcpConnection *models.MCPConnection,
		duration time.Duration,
		err error,
	)
}
