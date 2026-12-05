package services_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/clients"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/services"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_http_mcp_mocks/clients_mocks"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_http_mcp_mocks/metrics_mocks/interfaces_mocks"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenCallingMcpToolThroughTheRequesterTestingSuite struct {
	sut *services.MCPRequester

	mockMcpClient     *clients_mocks.MockMcpClientInterface
	mockMcpMetrics    *metrics_mocks.MockMcpMetricsInterface
	testMcpConnection *models.MCPConnection
	testTool          *models.Tool
}

func WhenCallingMcpToolThroughTheRequesterBeforeEach(t *testing.T) *WhenCallingMcpToolThroughTheRequesterTestingSuite {
	mockController := gomock.NewController(t)

	mockMcpClient := clients_mocks.NewMockMcpClientInterface(mockController)
	mockMcpMetrics := metrics_mocks.NewMockMcpMetricsInterface(mockController)

	return &WhenCallingMcpToolThroughTheRequesterTestingSuite{
		sut: services.NewMCPRequester(mockMcpClient, mockMcpMetrics),

		mockMcpClient:  mockMcpClient,
		mockMcpMetrics: mockMcpMetrics,
		testMcpConnection: &models.MCPConnection{
			Name:       "github",
			Url:        "https://mcp.github.example",
			HeaderAuth: map[string]string{"Authorization": "Bearer token"},
		},
		testTool: &models.Tool{
			Name: "search",
			InputScheme: models.ToolInputScheme{
				Type:       "object",
				Properties: map[string]models.ToolInputSchemeProperty{"query": {Type: "string"}},
			},
		},
	}
}

func TestWhenCallingMcpToolThroughTheRequester(t *testing.T) {
	t.Parallel()

	t.Run("Given a string property receives a number", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCallingMcpToolThroughTheRequesterTestingSuite) {
			suite.mockMcpClient.EXPECT().
				CallTool(
					gomock.Any(),
					suite.testMcpConnection.Url,
					"search",
					map[string]any{"query": "42"},
					suite.testMcpConnection.HeaderAuth,
				).
				Return(&mcp.CallToolResult{Content: []mcp.Content{}}, nil)
			suite.mockMcpMetrics.EXPECT().
				RecordToolCall(gomock.Any(), suite.testMcpConnection, "search", gomock.Any(), nil, false)
		}

		t.Run("Should send it as a string", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.CallTool(
				context.Background(),
				suite.testMcpConnection,
				suite.testTool,
				map[string]any{"query": 42.0},
			)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the server answers 500", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCallingMcpToolThroughTheRequesterTestingSuite) {
			serverError := &clients.McpStatusError{Method: "tools/call", StatusCode: http.StatusInternalServerError}
			suite.mockMcpClient.EXPECT().CallTool(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, serverError)
			suite.mockMcpMetrics.EXPECT().
				RecordToolCall(gomock.Any(), suite.testMcpConnection, "search", gomock.Any(), serverError, false)
		}

		t.Run("Should keep the status error", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.CallTool(context.Background(), suite.testMcpConnection, suite.testTool, nil)

			var statusErr *clients.McpStatusError
			if assert.ErrorAs(t, err, &statusErr) {
				assert.Equal(t, http.StatusInternalServerError, statusErr.StatusCode)
			}
		})
	})

	t.Run("Given the transport fails outright", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCallingMcpToolThroughTheRequesterTestingSuite) {
			transportError := errors.New("connection refused")
			suite.mockMcpClient.EXPECT().CallTool(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, transportError)
			suite.mockMcpMetrics.EXPECT().
				RecordToolCall(gomock.Any(), suite.testMcpConnection, "search", gomock.Any(), transportError, false)
		}

		t.Run("Should pass the reason through untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.CallTool(context.Background(), suite.testMcpConnection, suite.testTool, nil)

			assert.ErrorContains(t, err, "connection refused")
		})
	})

	t.Run("Given the tool reports its own failure", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCallingMcpToolThroughTheRequesterTestingSuite) {
			result := &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "tool failed"}}}
			suite.mockMcpClient.EXPECT().CallTool(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(result, nil)
			suite.mockMcpMetrics.EXPECT().
				RecordToolCall(gomock.Any(), suite.testMcpConnection, "search", gomock.Any(), nil, true)
		}

		t.Run("Should hand the failure to the model", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			output, err := suite.sut.CallTool(context.Background(), suite.testMcpConnection, suite.testTool, nil)

			assert.NoError(t, err)
			assert.Equal(t, true, output["isError"])
		})
	})

	t.Run("Given the tool succeeds", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenCallingMcpToolThroughTheRequesterTestingSuite) {
			result := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "found"}}}
			suite.mockMcpClient.EXPECT().CallTool(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(result, nil)
			suite.mockMcpMetrics.EXPECT().
				RecordToolCall(gomock.Any(), suite.testMcpConnection, "search", gomock.Any(), nil, false)
		}

		t.Run("Should return the tool's result", func(t *testing.T) {
			t.Parallel()

			suite := WhenCallingMcpToolThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			output, err := suite.sut.CallTool(context.Background(), suite.testMcpConnection, suite.testTool, nil)

			assert.NoError(t, err)
			assert.Equal(t, []any{map[string]any{"type": "text", "text": "found"}}, output["content"])
		})
	})
}
