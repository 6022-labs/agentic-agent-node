package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	reasoning_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/clients"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning_http_mcp/services"
	clients_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_http_mcp_mocks/clients_mocks"
	metrics_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_http_mcp_mocks/metrics_mocks/interfaces_mocks"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenListingMcpToolsThroughTheRequesterTestingSuite struct {
	sut *services.MCPRequester

	mockMcpClient     *clients_mocks.MockMcpClientInterface
	mockMcpMetrics    *metrics_mocks.MockMcpMetricsInterface
	testMcpConnection *models.MCPConnection
}

func WhenListingMcpToolsThroughTheRequesterBeforeEach(
	t *testing.T,
) *WhenListingMcpToolsThroughTheRequesterTestingSuite {
	mockController := gomock.NewController(t)

	mockMcpClient := clients_mocks.NewMockMcpClientInterface(mockController)
	mockMcpMetrics := metrics_mocks.NewMockMcpMetricsInterface(mockController)

	return &WhenListingMcpToolsThroughTheRequesterTestingSuite{
		sut: services.NewMCPRequester(mockMcpClient, mockMcpMetrics),

		mockMcpClient:  mockMcpClient,
		mockMcpMetrics: mockMcpMetrics,
		testMcpConnection: &models.MCPConnection{
			Name:       "github",
			Url:        "https://mcp.github.example",
			HeaderAuth: map[string]string{"Authorization": "Bearer wrong"},
		},
	}
}

func (suite *WhenListingMcpToolsThroughTheRequesterTestingSuite) listsTool(inputSchema string) {
	tool := &mcp.Tool{Name: "search", Description: "search tool", InputSchema: json.RawMessage(inputSchema)}
	suite.mockMcpClient.EXPECT().
		ListTools(gomock.Any(), suite.testMcpConnection.Url, suite.testMcpConnection.HeaderAuth).
		Return([]*mcp.Tool{tool}, nil)
	suite.mockMcpMetrics.EXPECT().RecordListTools(gomock.Any(), suite.testMcpConnection, gomock.Any(), nil)
}

func TestWhenListingMcpToolsThroughTheRequester(t *testing.T) {
	t.Parallel()

	t.Run("Given the server answers 401", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingMcpToolsThroughTheRequesterTestingSuite) {
			unauthorized := &clients.McpStatusError{Method: "tools/list", StatusCode: http.StatusUnauthorized}
			suite.mockMcpClient.EXPECT().ListTools(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, unauthorized)
			suite.mockMcpMetrics.EXPECT().
				RecordListTools(gomock.Any(), suite.testMcpConnection, gomock.Any(), unauthorized)
		}

		t.Run("Should surface the unauthorized sentinel", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.testMcpConnection)

			assert.ErrorIs(t, err, reasoning_interfaces.ErrMCPUnauthorized)
		})
	})

	t.Run("Given the server answers 403", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingMcpToolsThroughTheRequesterTestingSuite) {
			forbidden := &clients.McpStatusError{Method: "tools/list", StatusCode: http.StatusForbidden}
			suite.mockMcpClient.EXPECT().ListTools(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, forbidden)
			suite.mockMcpMetrics.EXPECT().
				RecordListTools(gomock.Any(), suite.testMcpConnection, gomock.Any(), forbidden)
		}

		t.Run("Should surface the unauthorized sentinel", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.testMcpConnection)

			assert.ErrorIs(t, err, reasoning_interfaces.ErrMCPUnauthorized)
		})
	})

	t.Run("Given the server answers 500", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingMcpToolsThroughTheRequesterTestingSuite) {
			serverError := &clients.McpStatusError{Method: "tools/list", StatusCode: http.StatusInternalServerError}
			suite.mockMcpClient.EXPECT().ListTools(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, serverError)
			suite.mockMcpMetrics.EXPECT().
				RecordListTools(gomock.Any(), suite.testMcpConnection, gomock.Any(), serverError)
		}

		t.Run("Should not blame the credentials", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.testMcpConnection)

			assert.NotErrorIs(t, err, reasoning_interfaces.ErrMCPUnauthorized)
		})

		t.Run("Should keep the status error", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.testMcpConnection)

			var statusErr *clients.McpStatusError
			if assert.ErrorAs(t, err, &statusErr) {
				assert.Equal(t, http.StatusInternalServerError, statusErr.StatusCode)
			}
		})
	})

	t.Run("Given the transport fails outright", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingMcpToolsThroughTheRequesterTestingSuite) {
			transportError := errors.New("connection refused")
			suite.mockMcpClient.EXPECT().ListTools(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, transportError)
			suite.mockMcpMetrics.EXPECT().
				RecordListTools(gomock.Any(), suite.testMcpConnection, gomock.Any(), transportError)
		}

		t.Run("Should pass the reason through untouched", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.testMcpConnection)

			assert.ErrorContains(t, err, "connection refused")
			assert.NotErrorIs(t, err, reasoning_interfaces.ErrMCPUnauthorized)
		})
	})

	t.Run("Given a tool's input schema is not a JSON object", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingMcpToolsThroughTheRequesterTestingSuite) {
			tool := &mcp.Tool{Name: "search", InputSchema: json.RawMessage(`"oops"`)}
			suite.mockMcpClient.EXPECT().ListTools(gomock.Any(), gomock.Any(), gomock.Any()).
				Return([]*mcp.Tool{tool}, nil)
			suite.mockMcpMetrics.EXPECT().
				RecordListTools(gomock.Any(), suite.testMcpConnection, gomock.Any(), gomock.Not(gomock.Nil()))
		}

		t.Run("Should fail the listing", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.ListTools(context.Background(), suite.testMcpConnection)

			assert.ErrorContains(t, err, "failed to list MCP tools")
		})
	})

	t.Run("Given the server lists a tool", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenListingMcpToolsThroughTheRequesterTestingSuite) {
			suite.listsTool(`{"type": "object", "properties": {"query": {"type": "string"}}}`)
		}

		t.Run("Should return it as a domain tool", func(t *testing.T) {
			t.Parallel()

			suite := WhenListingMcpToolsThroughTheRequesterBeforeEach(t)
			initSuite(suite)

			tools, err := suite.sut.ListTools(context.Background(), suite.testMcpConnection)

			assert.NoError(t, err)
			if assert.Len(t, tools, 1) {
				assert.Equal(t, "search", tools[0].Name)
				assert.Equal(t, "search tool", tools[0].Description)
				assert.Equal(t, "string", tools[0].InputScheme.Properties["query"].Type)
			}
		})
	})
}
