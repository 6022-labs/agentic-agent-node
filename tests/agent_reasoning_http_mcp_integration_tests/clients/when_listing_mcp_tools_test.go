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
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

type WhenListingMcpToolsTestingSuite struct {
	sut    *clients.McpClient
	server *httptest.Server
}

func WhenListingMcpToolsBeforeEach(t *testing.T, handler http.Handler) *WhenListingMcpToolsTestingSuite {
	t.Helper()
	server := httptest.NewServer(handler)
	sut := clients.NewMcpClient(clients.NewMcpClientParams{
		Logger:     zap.NewNop(),
		HttpClient: http.DefaultClient,
	})
	return &WhenListingMcpToolsTestingSuite{
		sut:    sut,
		server: server,
	}
}

func WhenListingMcpToolsAfterEach(suite *WhenListingMcpToolsTestingSuite) {
	suite.server.Close()
}

func (suite *WhenListingMcpToolsTestingSuite) toolNames(tools []*mcp.Tool) []string {
	return lo.Map(tools, func(tool *mcp.Tool, _ int) string { return tool.Name })
}

func TestWhenListingMcpTools(t *testing.T) {
	t.Parallel()

	t.Run("Given the context is already cancelled", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().Build()

		t.Run("Should abort the request instead of hitting the server", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, err := suite.sut.ListTools(ctx, suite.server.URL, nil)
			assert.ErrorIs(t, err, context.Canceled)
		})
	})

	t.Run("Given the MCP server is unreachable", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().Build()

		t.Run("Should return a transport error without a status", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			WhenListingMcpToolsAfterEach(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.server.URL, nil)

			var statusErr *clients.McpStatusError
			assert.ErrorContains(t, err, "MCP tools/list failed")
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

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.server.URL, nil)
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

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			_, err := suite.sut.ListTools(
				context.Background(),
				suite.server.URL,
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
			WithRequiredHeader("Authorization", "Bearer token", http.StatusUnauthorized).
			Build()

		t.Run("Should return the status so the requester can map it", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			_, err := suite.sut.ListTools(
				context.Background(),
				suite.server.URL,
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
			WithRequiredHeader("Authorization", "Bearer token", http.StatusForbidden).
			Build()

		t.Run("Should return the status so the requester can map it", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			_, err := suite.sut.ListTools(
				context.Background(),
				suite.server.URL,
				map[string]string{"Authorization": "Bearer wrong"},
			)

			var statusErr *clients.McpStatusError
			if assert.ErrorAs(t, err, &statusErr) {
				assert.Equal(t, http.StatusForbidden, statusErr.StatusCode)
			}
		})
	})

	t.Run("Given the context expires while a session-keeping server hangs on the list", func(t *testing.T) {
		t.Parallel()

		release := make(chan struct{})
		handler := server_builders.NewMcpServerBuilder().WithLegacyProtocol().WithHangingToolsList(release).Build()

		t.Run("Should return without waiting for the session to close", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)
			defer close(release)

			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()

			start := time.Now()
			_, err := suite.sut.ListTools(ctx, suite.server.URL, nil)

			assert.ErrorIs(t, err, context.DeadlineExceeded)
			assert.Less(t, time.Since(start), 2*time.Second)
		})
	})

	t.Run("Given the context expires while a session-keeping server is slow to start the session", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().
			WithLegacyProtocol().
			WithTools("alpha").
			WithSlowInitializedNotification(3 * time.Second).
			WithSlowSessionClose(3 * time.Second).
			Build()

		t.Run("Should return without waiting for the session to close", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
			defer cancel()

			start := time.Now()
			_, err := suite.sut.ListTools(ctx, suite.server.URL, nil)

			assert.ErrorIs(t, err, context.DeadlineExceeded)
			assert.Less(t, time.Since(start), 2*time.Second)
		})
	})

	t.Run("Given the MCP server returns a JSON-RPC error", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().WithListToolsError(-32000, "tools unavailable").Build()

		t.Run("Should return the server's error", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.server.URL, nil)

			var rpcError *clients.McpRpcError
			if assert.ErrorAs(t, err, &rpcError) {
				assert.Equal(t, int64(-32000), rpcError.Code)
				assert.Equal(t, "tools unavailable", rpcError.Message)
			}
		})
	})

	t.Run("Given the MCP server never stops paging its tools", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().WithTools("alpha").WithEndlessToolPages().Build()

		t.Run("Should give up with an error", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.server.URL, nil)

			assert.ErrorContains(t, err, "more than 50 pages of tools")
		})
	})

	t.Run("Given the MCP server lists no tools", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().Build()

		t.Run("Should return an empty tool list", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			tools, err := suite.sut.ListTools(context.Background(), suite.server.URL, nil)

			assert.NoError(t, err)
			assert.Empty(t, tools)
		})
	})

	t.Run("Given the MCP server lists a tool", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().WithTools("alpha").Build()

		t.Run("Should return the tool as the server described it", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			tools, err := suite.sut.ListTools(context.Background(), suite.server.URL, nil)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.Equal(t, "alpha", tools[0].Name)
				assert.Equal(t, "alpha title", tools[0].Title)
				assert.Equal(t, "alpha tool", tools[0].Description)
				assert.Equal(t, "object", tools[0].InputSchema.(map[string]any)["type"])
			}
		})
	})

	t.Run("Given the MCP server pages its tools and requires the auth headers", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().
			WithTools("alpha", "beta", "gamma").
			WithPageSize(2).
			WithRequiredHeader("Authorization", "Bearer token", http.StatusUnauthorized).
			Build()

		t.Run("Should return the tools of every page", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			tools, err := suite.sut.ListTools(
				context.Background(),
				suite.server.URL,
				map[string]string{"Authorization": "Bearer token"},
			)

			assert.NoError(t, err)
			assert.ElementsMatch(t, []string{"alpha", "beta", "gamma"}, suite.toolNames(tools))
		})
	})

	t.Run("Given a session-keeping server is slow to close the session", func(t *testing.T) {
		t.Parallel()

		handler := server_builders.NewMcpServerBuilder().
			WithLegacyProtocol().
			WithTools("alpha").
			WithSlowSessionClose(3 * time.Second).
			Build()

		t.Run("Should return the tools without waiting for the session to close", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			start := time.Now()
			tools, err := suite.sut.ListTools(context.Background(), suite.server.URL, nil)

			assert.NoError(t, err)
			assert.ElementsMatch(t, []string{"alpha"}, suite.toolNames(tools))
			assert.Less(t, time.Since(start), 2*time.Second)
		})
	})

	t.Run("Given the MCP server keeps the event stream open after answering", func(t *testing.T) {
		t.Parallel()

		clientLeft := make(chan struct{}, 8)
		handler := server_builders.NewMcpServerBuilder().WithTools("alpha").WithHeldStreams(clientLeft).Build()

		t.Run("Should drop the stream once the list returns", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.server.URL, nil)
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

		handler := server_builders.NewMcpServerBuilder().WithLegacyProtocol().WithTools("alpha").Build()

		t.Run("Should return the tools", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsBeforeEach(t, handler)
			defer WhenListingMcpToolsAfterEach(suite)

			tools, err := suite.sut.ListTools(context.Background(), suite.server.URL, nil)

			assert.NoError(t, err)
			assert.ElementsMatch(t, []string{"alpha"}, suite.toolNames(tools))
		})
	})
}
