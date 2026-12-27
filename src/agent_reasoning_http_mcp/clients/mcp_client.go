package clients

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/transports"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/dig"
	"go.uber.org/zap"
)

const (
	MethodListTools = "tools/list"
	MethodCallTool  = "tools/call"

	clientName    = "agentic-agent-node"
	clientVersion = "1.0.0"

	// maxToolsPages bounds tools/list paging, which a server could otherwise keep going forever.
	maxToolsPages = 50

	// rejectedByTransportCode is go-sdk's internal ErrRejected: the transport failed, the server sent no error.
	rejectedByTransportCode = -32005
)

// McpStatusError carries a non-2xx MCP response so the requester can read the status instead of a message.
type McpStatusError struct {
	Method     string
	StatusCode int
}

func (e *McpStatusError) Error() string {
	return fmt.Sprintf("unexpected MCP %s status code: %d", e.Method, e.StatusCode)
}

// McpRpcError is the JSON-RPC error an MCP server answered instead of a result.
type McpRpcError struct {
	Method  string
	Code    int64
	Message string
}

func (e *McpRpcError) Error() string {
	return fmt.Sprintf("MCP %s returned error %d: %s", e.Method, e.Code, e.Message)
}

type McpClientInterface interface {
	// ListTools lists every tool across pages. A server's JSON-RPC error is an *McpRpcError, a non-2xx
	// response an *McpStatusError.
	ListTools(ctx context.Context, mcpServerUrl string, headers map[string]string) ([]*mcp.Tool, error)
	// CallTool runs one tool, failing the way ListTools does; a tool reporting its own failure is a result
	// with IsError, not an error.
	CallTool(
		ctx context.Context,
		mcpServerUrl string,
		toolName string,
		input map[string]any,
		headers map[string]string,
	) (*mcp.CallToolResult, error)
}

// McpClient opens one go-sdk session per call, so the SDK negotiates the protocol version with each server.
type McpClient struct {
	policies   CallerPolicies
	logger     *zap.Logger
	httpClient *http.Client
	mcpClient  *mcp.Client
}

type NewMcpClientParams struct {
	dig.In

	Policies   CallerPolicies
	Logger     *zap.Logger
	HttpClient *http.Client `name:"mcp-http-client"`
}

func NewMcpClient(
	params NewMcpClientParams,
) *McpClient {
	return &McpClient{
		policies:   params.Policies,
		logger:     params.Logger,
		httpClient: params.HttpClient,
		mcpClient:  mcp.NewClient(&mcp.Implementation{Name: clientName, Version: clientVersion}, nil),
	}
}

func (c *McpClient) ListTools(
	ctx context.Context,
	mcpServerUrl string,
	headers map[string]string,
) ([]*mcp.Tool, error) {
	var tools []*mcp.Tool

	err := c.run(ctx, MethodListTools, mcpServerUrl, headers, func(
		ctx context.Context,
		session *mcp.ClientSession,
	) error {
		params := &mcp.ListToolsParams{}
		for range maxToolsPages {
			page, err := session.ListTools(ctx, params)
			if err != nil {
				return err
			}

			tools = append(tools, page.Tools...)

			if page.NextCursor == "" {
				return nil
			}
			params = &mcp.ListToolsParams{Cursor: page.NextCursor}
		}
		return fmt.Errorf("MCP server sent more than %d pages of tools", maxToolsPages)
	})
	if err != nil {
		return nil, err
	}

	return tools, nil
}

func (c *McpClient) CallTool(
	ctx context.Context,
	mcpServerUrl string,
	toolName string,
	input map[string]any,
	headers map[string]string,
) (*mcp.CallToolResult, error) {
	var result *mcp.CallToolResult

	err := c.run(ctx, MethodCallTool, mcpServerUrl, headers, func(
		ctx context.Context,
		session *mcp.ClientSession,
	) error {
		var err error
		result, err = session.CallTool(ctx, &mcp.CallToolParams{Name: toolName, Arguments: input})
		return err
	})
	if err != nil {
		return nil, err
	}

	return result, nil
}

// run returns as soon as the call is answered or ctx is done, so no caller waits on a session's DELETE.
func (c *McpClient) run(
	ctx context.Context,
	method string,
	mcpServerUrl string,
	headers map[string]string,
	operation func(ctx context.Context, session *mcp.ClientSession) error,
) error {
	outcome := make(chan error, 1)
	go c.exchange(ctx, method, mcpServerUrl, headers, operation, outcome)

	select {
	case err := <-outcome:
		return err
	case <-ctx.Done():
		return fmt.Errorf("MCP %s failed: %w", method, ctx.Err())
	}
}

// exchange opens a session, runs operation on it, answers on outcome, then closes the session.
func (c *McpClient) exchange(
	ctx context.Context,
	method string,
	mcpServerUrl string,
	headers map[string]string,
	operation func(ctx context.Context, session *mcp.ClientSession) error,
	outcome chan<- error,
) {
	// The SDK drains a response stream on the request's context after answering, so ending it frees the connection.
	callCtx, cancelCall := context.WithCancel(ctx)

	roundTripper := transports.NewMcpRoundTripper(c.httpClient.Transport, headers)
	redirect := c.httpClient.CheckRedirect
	if method == MethodCallTool {
		signer, err := c.policies.forCall(ctx, mcpServerUrl)
		if err != nil {
			cancelCall()
			outcome <- err
			return
		}
		if signer != nil {
			roundTripper.SetCallerSigner(signer)
			redirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
		}
	}
	transport := &mcp.StreamableClientTransport{
		Endpoint: mcpServerUrl,
		HTTPClient: &http.Client{
			Transport:     roundTripper,
			CheckRedirect: redirect,
			Timeout:       c.httpClient.Timeout,
		},
		MaxRetries:           -1,
		DisableStandaloneSSE: true,
	}

	c.logger.Debug("Sending MCP request", zap.String("url", mcpServerUrl), zap.String("method", method))

	session, err := c.mcpClient.Connect(callCtx, transport, nil)
	if err == nil {
		err = operation(callCtx, session)
	}
	failedStatus := roundTripper.FailedStatus()
	cancelCall()

	outcome <- c.classify(method, mcpServerUrl, err, failedStatus)

	if session != nil {
		c.closeSession(session, mcpServerUrl)
	}
}

func (c *McpClient) classify(method string, mcpServerUrl string, err error, failedStatus int) error {
	if err == nil {
		return nil
	}

	// A 2026-07-28 server answers a JSON-RPC error with a 4xx, so its error wins, except a credential refusal.
	wireError, isWireError := errors.AsType[*jsonrpc.Error](err)
	isServerError := isWireError && wireError.Code != rejectedByTransportCode
	if isServerError && failedStatus != http.StatusUnauthorized && failedStatus != http.StatusForbidden {
		return &McpRpcError{Method: method, Code: wireError.Code, Message: wireError.Message}
	}

	if failedStatus != 0 {
		c.logger.Warn("MCP request returned unexpected status code",
			zap.String("url", mcpServerUrl),
			zap.String("method", method),
			zap.Int("status_code", failedStatus),
			zap.Error(err),
		)
		return &McpStatusError{Method: method, StatusCode: failedStatus}
	}

	return fmt.Errorf("MCP %s failed: %w", method, err)
}

func (c *McpClient) closeSession(session *mcp.ClientSession, mcpServerUrl string) {
	if err := session.Close(); err != nil {
		c.logger.Debug("Closing MCP session failed", zap.String("url", mcpServerUrl), zap.Error(err))
	}
}
