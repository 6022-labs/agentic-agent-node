package server_builders

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	McpEchoToolName    = "echo"
	McpFailingToolName = "fail"
	McpHangingToolName = "hang"
)

// McpServerBuilder builds a go-sdk MCP server over streamable HTTP, stateless on the latest protocol by default.
type McpServerBuilder struct {
	protocolVersions []string
	stateless        bool
	pageSize         int
	tools            map[*mcp.Tool]mcp.ToolHandler
	listToolsError   *jsonrpc.Error
	release          <-chan struct{}
	endlessToolPages bool
	hangToolsList    bool
	clientLeft       chan<- struct{}
	closeDelay       time.Duration
	initializedDelay time.Duration
	headerName       string
	headerValue      string
	refusalStatus    int
}

func NewMcpServerBuilder() *McpServerBuilder {
	return &McpServerBuilder{stateless: true, tools: map[*mcp.Tool]mcp.ToolHandler{}}
}

// WithLegacyProtocol serves only 2025-11-25 with sessions, the way a server predating 2026-07-28 does.
func (b *McpServerBuilder) WithLegacyProtocol() *McpServerBuilder {
	b.protocolVersions = []string{"2025-11-25"}
	b.stateless = false
	return b
}

func (b *McpServerBuilder) WithPageSize(pageSize int) *McpServerBuilder {
	b.pageSize = pageSize
	return b
}

// WithTools adds tools that take a string "value" and answer an empty result.
func (b *McpServerBuilder) WithTools(names ...string) *McpServerBuilder {
	for _, name := range names {
		b.tools[b.tool(name)] = b.handleNoop
	}
	return b
}

// WithEchoTool adds McpEchoToolName, which answers "echoed " followed by its "value" argument.
func (b *McpServerBuilder) WithEchoTool() *McpServerBuilder {
	b.tools[b.tool(McpEchoToolName)] = b.handleEcho
	return b
}

// WithFailingTool adds McpFailingToolName, which answers a result flagged isError.
func (b *McpServerBuilder) WithFailingTool() *McpServerBuilder {
	b.tools[b.tool(McpFailingToolName)] = b.handleFailing
	return b
}

// WithHangingTool adds McpHangingToolName, which ignores cancellation and answers only once release is closed.
func (b *McpServerBuilder) WithHangingTool(release <-chan struct{}) *McpServerBuilder {
	b.release = release
	b.tools[b.tool(McpHangingToolName)] = b.handleHanging
	return b
}

// WithHangingToolsList makes tools/list ignore cancellation and answer only once release is closed.
func (b *McpServerBuilder) WithHangingToolsList(release <-chan struct{}) *McpServerBuilder {
	b.release = release
	b.hangToolsList = true
	return b
}

// WithEndlessToolPages makes every tools/list page point to another one.
func (b *McpServerBuilder) WithEndlessToolPages() *McpServerBuilder {
	b.endlessToolPages = true
	return b
}

// WithHeldStreams keeps each event stream open after its answer and signals clientLeft once the client drops it.
func (b *McpServerBuilder) WithHeldStreams(clientLeft chan<- struct{}) *McpServerBuilder {
	b.clientLeft = clientLeft
	return b
}

// WithSlowSessionClose answers each session-closing DELETE only after delay.
func (b *McpServerBuilder) WithSlowSessionClose(delay time.Duration) *McpServerBuilder {
	b.closeDelay = delay
	return b
}

// WithSlowInitializedNotification answers notifications/initialized only after delay.
func (b *McpServerBuilder) WithSlowInitializedNotification(delay time.Duration) *McpServerBuilder {
	b.initializedDelay = delay
	return b
}

func (b *McpServerBuilder) WithListToolsError(code int64, message string) *McpServerBuilder {
	b.listToolsError = &jsonrpc.Error{Code: code, Message: message}
	return b
}

// WithRequiredHeader answers refusalStatus, with a JSON-RPC error body, to any request missing the header value.
func (b *McpServerBuilder) WithRequiredHeader(name string, value string, refusalStatus int) *McpServerBuilder {
	b.headerName = name
	b.headerValue = value
	b.refusalStatus = refusalStatus
	return b
}

func (b *McpServerBuilder) Build() http.Handler {
	server := mcp.NewServer(
		&mcp.Implementation{Name: "test-server", Version: "1.0.0"},
		&mcp.ServerOptions{PageSize: b.pageSize, SupportedProtocolVersions: b.protocolVersions},
	)

	for tool, handler := range b.tools {
		server.AddTool(tool, handler)
	}

	if b.listToolsError != nil {
		server.AddReceivingMiddleware(b.failListTools)
	}
	if b.endlessToolPages {
		server.AddReceivingMiddleware(b.pageToolsForever)
	}
	if b.hangToolsList {
		server.AddReceivingMiddleware(b.holdToolsList)
	}

	handler := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return server },
		&mcp.StreamableHTTPOptions{Stateless: b.stateless},
	)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if b.headerName != "" && r.Header.Get(b.headerName) != b.headerValue {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(b.refusalStatus)
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"unauthorized"}}`))
			return
		}
		if r.Method == http.MethodDelete {
			time.Sleep(b.closeDelay)
		}
		if b.initializedDelay > 0 {
			b.delayInitializedNotification(r)
		}
		handler.ServeHTTP(w, r)
		if b.clientLeft != nil && w.Header().Get("Content-Type") == "text/event-stream" {
			b.holdStream(w, r)
		}
	})
}

func (b *McpServerBuilder) delayInitializedNotification(r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	if bytes.Contains(body, []byte(`"notifications/initialized"`)) {
		time.Sleep(b.initializedDelay)
	}
}

func (b *McpServerBuilder) holdStream(w http.ResponseWriter, r *http.Request) {
	if flusher, ok := w.(http.Flusher); ok {
		flusher.Flush()
	}

	select {
	case <-r.Context().Done():
		select {
		case b.clientLeft <- struct{}{}:
		default:
		}
	case <-time.After(5 * time.Second):
	}
}

func (b *McpServerBuilder) pageToolsForever(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		if listRequest, ok := request.(*mcp.ListToolsRequest); ok && listRequest.Params != nil {
			listRequest.Params.Cursor = ""
		}

		result, err := next(ctx, method, request)
		if listResult, ok := result.(*mcp.ListToolsResult); ok {
			listResult.NextCursor = "again"
		}
		return result, err
	}
}

func (b *McpServerBuilder) tool(name string) *mcp.Tool {
	return &mcp.Tool{
		Name:        name,
		Title:       name + " title",
		Description: name + " tool",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"value": map[string]any{"type": "string"}},
		},
	}
}

func (b *McpServerBuilder) handleNoop(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return &mcp.CallToolResult{Content: []mcp.Content{}}, nil
}

// handleEcho answers the "value" argument it was given.
func (b *McpServerBuilder) handleEcho(_ context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var arguments struct {
		Value string `json:"value"`
	}
	_ = json.Unmarshal(request.Params.Arguments, &arguments)

	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "echoed " + arguments.Value}}}, nil
}

func (b *McpServerBuilder) handleFailing(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "tool failed"}}}, nil
}

func (b *McpServerBuilder) handleHanging(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	<-b.release
	return &mcp.CallToolResult{Content: []mcp.Content{}}, nil
}

func (b *McpServerBuilder) holdToolsList(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		if method == "tools/list" {
			<-b.release
		}
		return next(ctx, method, request)
	}
}

func (b *McpServerBuilder) failListTools(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (mcp.Result, error) {
		if method == "tools/list" {
			return nil, b.listToolsError
		}
		return next(ctx, method, request)
	}
}
