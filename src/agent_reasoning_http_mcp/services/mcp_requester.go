package services

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	reasoning_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/clients"
	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/utils"
)

// MCPRequester runs the MCP client for a connection, maps its SDK types to the domain and records each outcome.
type MCPRequester struct {
	mcpClient  clients.McpClientInterface
	mcpMetrics metrics_interfaces.McpMetricsInterface
}

func NewMCPRequester(
	mcpClient clients.McpClientInterface,
	mcpMetrics metrics_interfaces.McpMetricsInterface,
) *MCPRequester {
	return &MCPRequester{
		mcpClient:  mcpClient,
		mcpMetrics: mcpMetrics,
	}
}

func (r *MCPRequester) ListTools(ctx context.Context, mcpConnection *models.MCPConnection) ([]*models.Tool, error) {
	if mcpConnection == nil {
		return nil, fmt.Errorf("MCP connection is nil")
	}

	start := time.Now()

	mcpTools, err := r.mcpClient.ListTools(ctx, mcpConnection.Url, mcpConnection.HeaderAuth)
	var tools []*models.Tool
	if err == nil {
		tools, err = utils.ToTools(mcpTools)
	}
	r.mcpMetrics.RecordListTools(ctx, mcpConnection, time.Since(start), err)
	if err != nil {
		// The console tells a refused credential apart from a broken server, so the status has to survive the port.
		statusErr, isStatusErr := errors.AsType[*clients.McpStatusError](err)
		if isStatusErr &&
			(statusErr.StatusCode == http.StatusUnauthorized || statusErr.StatusCode == http.StatusForbidden) {
			return nil, fmt.Errorf("%w: %w", reasoning_interfaces.ErrMCPUnauthorized, err)
		}
		return nil, fmt.Errorf("failed to list MCP tools: %w", err)
	}

	return tools, nil
}

func (r *MCPRequester) CallTool(
	ctx context.Context,
	mcpConnection *models.MCPConnection,
	tool *models.Tool,
	toolInput map[string]any,
) (map[string]any, error) {
	if mcpConnection == nil {
		return nil, fmt.Errorf("MCP connection is nil")
	}
	if tool == nil {
		return nil, fmt.Errorf("MCP tool is nil")
	}

	arguments := utils.ToToolArguments(tool.InputScheme, toolInput)

	start := time.Now()

	ctx = clients.WithConnectionID(ctx, mcpConnection.Id)
	result, err := r.mcpClient.CallTool(ctx, mcpConnection.Url, tool.Name, arguments, mcpConnection.HeaderAuth)
	var output map[string]any
	if err == nil {
		output, err = utils.ToToolResult(result)
	}
	r.mcpMetrics.RecordToolCall(ctx, mcpConnection, tool.Name, time.Since(start), err, err == nil && result.IsError)
	if err != nil {
		return nil, fmt.Errorf("failed to call MCP tool '%s': %w", tool.Name, err)
	}

	return output, nil
}
