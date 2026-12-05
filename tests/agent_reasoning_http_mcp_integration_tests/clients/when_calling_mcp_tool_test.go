package clients_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/clients"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/server_builders"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

type WhenCallingMcpToolTestingSuite struct {
	sut    *clients.McpClient
	server *httptest.Server
}

func WhenCallingMcpToolBeforeEach(t *testing.T, handler http.Handler) *WhenCallingMcpToolTestingSuite {
	t.Helper()
	server := httptest.NewServer(handler)
	sut := clients.NewMcpClient(clients.NewMcpClientParams{
		Logger:     zap.NewNop(),
		HttpClient: http.DefaultClient,
	})
	return &WhenCallingMcpToolTestingSuite{
		sut:    sut,
		server: server,
	}
}

func WhenCallingMcpToolAfterEach(suite *WhenCallingMcpToolTestingSuite) {
	suite.server.Close()
}

func (suite *WhenCallingMcpToolTestingSuite) text(result *mcp.CallToolResult) string {
	if len(result.Content) == 0 {
		return ""
	}
	if textContent, ok := result.Content[0].(*mcp.TextContent); ok {
		return textContent.Text
	}
	return ""
}

func TestWhenCallingMcpTool(t *testing.T) {
	t.Parallel()

	t.Run("Given the context is already cancelled", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().WithEchoTool().Build()

		t.Run("Should abort the request instead of hitting the server", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, err := suite.sut.CallTool(ctx, suite.server.URL, server_builders.McpEchoToolName, nil, nil)
			assert.ErrorIs(t, err, context.Canceled)
		})
	})

	t.Run("Given the MCP server is unreachable", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().WithEchoTool().Build()

		t.Run("Should return a transport error without a status", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			WhenCallingMcpToolAfterEach(suite)

			_, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpEchoToolName,
				nil,
				nil,
			)

			var statusErr *clients.McpStatusError
			assert.ErrorContains(t, err, "MCP tools/call failed")
			assert.NotErrorAs(t, err, &statusErr)
		})
	})

	t.Run("Given the MCP server returns a non-2xx", func(t *testing.T) {
		t.Parallel()

		handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})

		t.Run("Should return a McpStatusError with the 500", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			_, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpEchoToolName,
				nil,
				nil,
			)
			var statusErr *clients.McpStatusError
			if assert.ErrorAs(t, err, &statusErr) {
				assert.Equal(t, http.StatusInternalServerError, statusErr.StatusCode)
			}
		})
	})

	t.Run("Given the MCP server redirects to another origin", func(t *testing.T) {
		t.Parallel()

		var otherOriginHit atomic.Bool
		otherOrigin := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			otherOriginHit.Store(true)
		}))
		t.Cleanup(otherOrigin.Close)
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, otherOrigin.URL, http.StatusTemporaryRedirect)
		})

		t.Run("Should refuse to follow the redirect", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			_, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpEchoToolName,
				nil,
				map[string]string{"Authorization": "Bearer token"},
			)

			var statusErr *clients.McpStatusError
			if assert.ErrorAs(t, err, &statusErr) {
				assert.Equal(t, http.StatusTemporaryRedirect, statusErr.StatusCode)
			}
			assert.False(t, otherOriginHit.Load())
		})
	})

	t.Run("Given the MCP server refuses the auth headers", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().
			WithEchoTool().
			WithRequiredHeader("Authorization", "Bearer token", http.StatusUnauthorized).
			Build()

		t.Run("Should return the status so the requester can map it", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			_, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpEchoToolName,
				nil,
				map[string]string{"Authorization": "Bearer wrong"},
			)

			var statusErr *clients.McpStatusError
			if assert.ErrorAs(t, err, &statusErr) {
				assert.Equal(t, http.StatusUnauthorized, statusErr.StatusCode)
			}
		})
	})

	t.Run("Given the MCP server forbids the auth headers", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().
			WithEchoTool().
			WithRequiredHeader("Authorization", "Bearer token", http.StatusForbidden).
			Build()

		t.Run("Should return the status so the requester can map it", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			_, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpEchoToolName,
				nil,
				map[string]string{"Authorization": "Bearer wrong"},
			)

			var statusErr *clients.McpStatusError
			if assert.ErrorAs(t, err, &statusErr) {
				assert.Equal(t, http.StatusForbidden, statusErr.StatusCode)
			}
		})
	})

	t.Run("Given the context expires while a session-keeping server hangs on the tool", func(t *testing.T) {
		t.Parallel()

		release := make(chan struct{})
		handler := server_builders.NewMcpServerBuilder().WithLegacyProtocol().WithHangingTool(release).Build()

		t.Run("Should return without waiting for the session to close", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)
			defer close(release)

			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()

			start := time.Now()
			_, err := suite.sut.CallTool(ctx, suite.server.URL, server_builders.McpHangingToolName, nil, nil)

			assert.ErrorIs(t, err, context.DeadlineExceeded)
			assert.Less(t, time.Since(start), 2*time.Second)
		})
	})

	t.Run("Given the context expires while a session-keeping server is slow to start the session", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().
			WithLegacyProtocol().
			WithEchoTool().
			WithSlowInitializedNotification(3 * time.Second).
			WithSlowSessionClose(3 * time.Second).
			Build()

		t.Run("Should return without waiting for the session to close", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()

			start := time.Now()
			_, err := suite.sut.CallTool(ctx, suite.server.URL, server_builders.McpEchoToolName, nil, nil)

			assert.ErrorIs(t, err, context.DeadlineExceeded)
			assert.Less(t, time.Since(start), 2*time.Second)
		})
	})

	t.Run("Given the MCP server returns a JSON-RPC error", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().Build()

		t.Run("Should return the server's error", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			_, err := suite.sut.CallTool(context.Background(), suite.server.URL, "missing", nil, nil)

			var rpcError *clients.McpRpcError
			if assert.ErrorAs(t, err, &rpcError) {
				assert.Equal(t, int64(-32602), rpcError.Code)
				assert.Contains(t, rpcError.Message, "missing")
			}
		})
	})

	t.Run("Given the tool reports its own failure", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().WithFailingTool().Build()

		t.Run("Should return the result flagged isError", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			res, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpFailingToolName,
				nil,
				nil,
			)

			assert.NoError(t, err)
			assert.True(t, res.IsError)
		})
	})

	t.Run("Given the MCP server requires the auth headers", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().
			WithEchoTool().
			WithRequiredHeader("Authorization", "Bearer token", http.StatusUnauthorized).
			Build()

		t.Run("Should return the tool output for the arguments sent", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			res, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpEchoToolName,
				map[string]any{"value": "hi"},
				map[string]string{"Authorization": "Bearer token"},
			)

			assert.NoError(t, err)
			assert.Equal(t, "echoed hi", suite.text(res))
		})
	})

	t.Run("Given a session-keeping server is slow to close the session", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().
			WithLegacyProtocol().
			WithEchoTool().
			WithSlowSessionClose(3 * time.Second).
			Build()

		t.Run("Should return the tool output without waiting for the session to close", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			start := time.Now()
			res, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpEchoToolName,
				map[string]any{"value": "hi"},
				nil,
			)

			assert.NoError(t, err)
			assert.Equal(t, "echoed hi", suite.text(res))
			assert.Less(t, time.Since(start), 2*time.Second)
		})
	})

	t.Run("Given the MCP server keeps the event stream open after answering", func(t *testing.T) {
		t.Parallel()

		clientLeft := make(chan struct{}, 8)
		handler := server_builders.NewMcpServerBuilder().WithEchoTool().WithHeldStreams(clientLeft).Build()

		t.Run("Should drop the stream once the call returns", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			_, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpEchoToolName,
				map[string]any{"value": "hi"},
				nil,
			)
			assert.NoError(t, err)

			select {
			case <-clientLeft:
			case <-time.After(2 * time.Second):
				assert.Fail(t, "the client kept the event stream open")
			}
		})
	})

	t.Run("Given the MCP server only speaks a protocol older than 2026-07-28", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().WithLegacyProtocol().WithEchoTool().Build()

		t.Run("Should return the tool output for the arguments sent", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolBeforeEach(t, handler)
			defer WhenCallingMcpToolAfterEach(suite)

			res, err := suite.sut.CallTool(
				context.Background(),
				suite.server.URL,
				server_builders.McpEchoToolName,
				map[string]any{"value": "hi"},
				nil,
			)

			assert.NoError(t, err)
			assert.Equal(t, "echoed hi", suite.text(res))
		})
	})
}
