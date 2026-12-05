package services_test

import (
	"context"
	"errors"
	"testing"

	identity_enums "github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	traces_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/traces/interfaces"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	identity_repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/repositories_mocks"
	identity_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/services_mocks/interfaces_mocks"
	traces_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/traces_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

type WhenLoadingAgentContextTestingSuite struct {
	sut *services.AgentContextLoader

	mockAgentResolver              *identity_interfaces_mocks.MockAgentResolverInterface
	mockAgentAddressRepository     *identity_repositories_mocks.MockAgentAddressRepositoryInterface
	mockLLMConnectionRepository    *repositories_mocks.MockLLMConnectionRepositoryInterface
	mockAgentGuidanceRepository    *repositories_mocks.MockAgentGuidanceRepositoryInterface
	mockMCPConnectionRepository    *repositories_mocks.MockMCPConnectionRepositoryInterface
	mockMCPHeaderAuthSecretStorage *interfaces_mocks.MockMCPHeaderAuthSecretStorageInterface
	mockMcpRequester               *interfaces_mocks.MockMcpRequesterInterface
}

type loadingAgentContextConfig struct {
	selfTools      []*models.Tool
	selfToolRows   []models.SelfTool
	defaultEnabled map[string]bool
}

type loadingAgentContextOption func(*loadingAgentContextConfig)

func withSelfTools(selfTools ...*models.Tool) loadingAgentContextOption {
	return func(c *loadingAgentContextConfig) { c.selfTools = selfTools }
}

func withStoredSelfTools(rows []models.SelfTool) loadingAgentContextOption {
	return func(c *loadingAgentContextConfig) { c.selfToolRows = rows }
}

func withDefaultEnabled(defaultEnabled map[string]bool) loadingAgentContextOption {
	return func(c *loadingAgentContextConfig) { c.defaultEnabled = defaultEnabled }
}

// WhenLoadingAgentContextBeforeEach defaults every registered self tool to enabled with no stored rows.
func WhenLoadingAgentContextBeforeEach(
	t *testing.T,
	opts ...loadingAgentContextOption,
) *WhenLoadingAgentContextTestingSuite {
	config := &loadingAgentContextConfig{}
	for _, opt := range opts {
		opt(config)
	}
	if config.defaultEnabled == nil {
		config.defaultEnabled = make(map[string]bool, len(config.selfTools))
		for _, tool := range config.selfTools {
			config.defaultEnabled[tool.Name] = true
		}
	}

	mockController := gomock.NewController(t)

	mockAgentResolver := identity_interfaces_mocks.NewMockAgentResolverInterface(mockController)
	mockAgentAddressRepository := identity_repositories_mocks.NewMockAgentAddressRepositoryInterface(mockController)
	mockLLMConnectionRepository := repositories_mocks.NewMockLLMConnectionRepositoryInterface(mockController)
	mockAgentGuidanceRepository := repositories_mocks.NewMockAgentGuidanceRepositoryInterface(mockController)
	mockMCPConnectionRepository := repositories_mocks.NewMockMCPConnectionRepositoryInterface(mockController)
	mockMCPHeaderAuthSecretStorage := interfaces_mocks.NewMockMCPHeaderAuthSecretStorageInterface(mockController)
	mockMcpRequester := interfaces_mocks.NewMockMcpRequesterInterface(mockController)

	mockSelfToolRegistry := interfaces_mocks.NewMockSelfToolRegistryInterface(mockController)
	mockSelfToolRegistry.EXPECT().ListTools().Return(config.selfTools).AnyTimes()
	mockSelfToolRegistry.EXPECT().ListDefaultEnabled().Return(config.defaultEnabled).AnyTimes()

	mockSelfToolRepository := repositories_mocks.NewMockSelfToolRepositoryInterface(mockController)
	mockSelfToolRepository.EXPECT().
		ListByAgentId(gomock.Any(), gomock.Any()).
		Return(config.selfToolRows, nil).
		AnyTimes()

	mockSpan := traces_interfaces_mocks.NewMockSpan(mockController)
	mockSpan.EXPECT().Fail(gomock.Any()).AnyTimes()
	mockSpan.EXPECT().End().AnyTimes()

	mockReasoningTracer := traces_interfaces_mocks.NewMockReasoningTracerInterface(mockController)
	mockReasoningTracer.EXPECT().StartListTools(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _ string) (context.Context, traces_interfaces.Span) {
			return ctx, mockSpan
		}).AnyTimes()

	return &WhenLoadingAgentContextTestingSuite{
		sut: services.NewAgentContextLoader(
			zap.NewNop(),
			mockAgentResolver,
			mockAgentAddressRepository,
			mockLLMConnectionRepository,
			mockAgentGuidanceRepository,
			mockMCPConnectionRepository,
			mockMCPHeaderAuthSecretStorage,
			mockMcpRequester,
			mockSelfToolRegistry,
			mockSelfToolRepository,
			mockReasoningTracer,
		),
		mockAgentResolver:              mockAgentResolver,
		mockAgentAddressRepository:     mockAgentAddressRepository,
		mockLLMConnectionRepository:    mockLLMConnectionRepository,
		mockAgentGuidanceRepository:    mockAgentGuidanceRepository,
		mockMCPConnectionRepository:    mockMCPConnectionRepository,
		mockMCPHeaderAuthSecretStorage: mockMCPHeaderAuthSecretStorage,
		mockMcpRequester:               mockMcpRequester,
	}
}

func (s *WhenLoadingAgentContextTestingSuite) expectMintedAgent() {
	s.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(model_builders.NewAgentBuilder().Build(), nil)
}

func (s *WhenLoadingAgentContextTestingSuite) expectLLMConnection() {
	s.mockLLMConnectionRepository.EXPECT().
		GetByAgentId(gomock.Any(), gomock.Any()).
		Return(model_builders.NewLLMConnectionBuilder().Build(), nil)
}

func (s *WhenLoadingAgentContextTestingSuite) expectMCPConnections(connections ...models.MCPConnection) {
	s.mockMCPConnectionRepository.EXPECT().ListByAgentId(gomock.Any(), gomock.Any()).Return(connections, nil)
}

func (s *WhenLoadingAgentContextTestingSuite) expectNoHeaderAuth() {
	s.mockMCPHeaderAuthSecretStorage.EXPECT().
		GetValue(gomock.Any(), gomock.Any(), gomock.Any()).
		Return("", false, nil).
		AnyTimes()
}

func (s *WhenLoadingAgentContextTestingSuite) expectGuidance(content string) {
	if content == "" {
		s.mockAgentGuidanceRepository.EXPECT().GetByAgentId(gomock.Any(), gomock.Any()).Return(nil, nil)
		return
	}
	s.mockAgentGuidanceRepository.EXPECT().
		GetByAgentId(gomock.Any(), gomock.Any()).
		Return(model_builders.NewAgentGuidanceBuilder().WithContent(content).Build(), nil)
}

func (s *WhenLoadingAgentContextTestingSuite) expectAddresses(addresses map[identity_enums.AddressType]string) {
	s.mockAgentAddressRepository.EXPECT().GetAllByAgentId(gomock.Any(), gomock.Any()).Return(addresses, nil)
}

// expectLoadedAgent lets every lookup after the MCP tools succeed with no guidance and no addresses.
func (s *WhenLoadingAgentContextTestingSuite) expectLoadedAgent(connections ...models.MCPConnection) {
	s.expectMintedAgent()
	s.expectLLMConnection()
	s.expectMCPConnections(connections...)
	s.expectGuidance("")
	s.expectAddresses(map[identity_enums.AddressType]string{})
}

func (s *WhenLoadingAgentContextTestingSuite) toolNames(tools []*models.Tool) []string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, tool.Name)
	}
	return names
}

func TestWhenLoadingAgentContext(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given the agent is not minted yet", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(nil, nil)
		}

		t.Run("Should return ErrAgentNotInitialized without loading its LLM connection", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.Nil(t, agentContext)
			assert.ErrorIs(t, err, apperrors.ErrAgentNotInitialized)
		})
	})

	t.Run("Given the LLM connection lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectMintedAgent()
			suite.mockLLMConnectionRepository.EXPECT().
				GetByAgentId(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("db down"))
		}

		t.Run("Should wrap the error before loading MCP connections", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.Nil(t, agentContext)
			assert.ErrorContains(t, err, "failed to load llm connection")
		})
	})

	t.Run("Given no LLM connection exists", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectMintedAgent()
			suite.mockLLMConnectionRepository.EXPECT().GetByAgentId(gomock.Any(), gomock.Any()).Return(nil, nil)
		}

		t.Run("Should return ErrLLMConnectionNotConfigured before loading MCP connections", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.Nil(t, agentContext)
			assert.ErrorIs(t, err, interfaces.ErrLLMConnectionNotConfigured)
		})
	})

	t.Run("Given the MCP header auth lookup fails", func(t *testing.T) {
		t.Parallel()

		mcpConnection := *model_builders.NewMCPConnectionBuilder().
			WithName("inventory").
			WithHeaderAuthKeys([]string{"Authorization"}).
			Build()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectMintedAgent()
			suite.expectLLMConnection()
			suite.expectMCPConnections(mcpConnection)
			suite.mockMCPHeaderAuthSecretStorage.EXPECT().
				GetValue(ctx, mcpConnection.Id, "Authorization").
				Return("", false, errors.New("vault down"))
		}

		t.Run("Should fail before listing any MCP tool", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.Nil(t, agentContext)
			assert.ErrorContains(t, err, "failed to load header auth")
		})
	})

	t.Run("Given listing tools fails for an MCP connection", func(t *testing.T) {
		t.Parallel()

		mcpConnection := *model_builders.NewMCPConnectionBuilder().WithName("inventory").Build()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectMintedAgent()
			suite.expectLLMConnection()
			suite.expectMCPConnections(mcpConnection)
			suite.expectNoHeaderAuth()
			suite.mockMcpRequester.EXPECT().ListTools(gomock.Any(), gomock.Any()).Return(nil, errors.New("mcp down"))
		}

		t.Run("Should return the listing error naming the connection", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.Nil(t, agentContext)
			assert.ErrorContains(t, err, `failed to list tools for mcp connection "inventory"`)
		})
	})

	t.Run("Given one of several MCP connections fails to list its tools", func(t *testing.T) {
		t.Parallel()

		connA := *model_builders.NewMCPConnectionBuilder().WithName("alpha").Build()
		connB := *model_builders.NewMCPConnectionBuilder().WithName("beta").Build()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectMintedAgent()
			suite.expectLLMConnection()
			suite.expectMCPConnections(connA, connB)
			suite.expectNoHeaderAuth()
			suite.mockMcpRequester.EXPECT().
				ListTools(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, conn *models.MCPConnection) ([]*models.Tool, error) {
					if conn.Name == "beta" {
						return nil, errors.New("mcp beta down")
					}
					return []*models.Tool{{Name: conn.Name + "_tool"}}, nil
				}).Times(2)
		}

		t.Run("Should fail the whole load", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.Nil(t, agentContext)
			assert.ErrorContains(t, err, `failed to list tools for mcp connection "beta"`)
		})
	})

	t.Run("Given the agent addresses lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectMintedAgent()
			suite.expectLLMConnection()
			suite.expectMCPConnections()
			suite.expectGuidance("")
			suite.mockAgentAddressRepository.EXPECT().
				GetAllByAgentId(gomock.Any(), gomock.Any()).
				Return(nil, errors.New("db down"))
		}

		t.Run("Should wrap the error", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.Nil(t, agentContext)
			assert.ErrorContains(t, err, "failed to load agent addresses")
		})
	})

	t.Run("Given an MCP connection needs header auth", func(t *testing.T) {
		t.Parallel()

		mcpConnection := *model_builders.NewMCPConnectionBuilder().
			WithName("inventory").
			WithHeaderAuthKeys([]string{"Authorization"}).
			Build()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectLoadedAgent(mcpConnection)
			suite.mockMCPHeaderAuthSecretStorage.EXPECT().
				GetValue(ctx, mcpConnection.Id, "Authorization").
				Return("Bearer secret", true, nil)
			suite.mockMcpRequester.EXPECT().
				ListTools(
					gomock.Any(),
					gomock.Cond(func(conn *models.MCPConnection) bool {
						return conn.HeaderAuth["Authorization"] == "Bearer secret"
					}),
				).
				Return([]*models.Tool{{Name: "fetch_items"}}, nil)
		}

		t.Run("Should list its tools with the hydrated header and key them by the connection", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.NoError(t, err)
			if assert.Len(t, agentContext.MCPTools, 1) {
				for conn, tools := range agentContext.MCPTools {
					assert.Equal(t, "Bearer secret", conn.HeaderAuth["Authorization"])
					assert.Equal(t, []string{"fetch_items"}, suite.toolNames(tools))
				}
			}
		})
	})

	t.Run("Given an MCP connection restricts its allowed tool patterns", func(t *testing.T) {
		t.Parallel()

		mcpConnection := *model_builders.NewMCPConnectionBuilder().
			WithName("inventory").
			WithHeaderAuthKeys(nil).
			WithAllowedToolPatterns([]string{"fetch_.*"}).
			Build()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectLoadedAgent(mcpConnection)
			suite.mockMcpRequester.EXPECT().
				ListTools(gomock.Any(), gomock.Any()).
				Return([]*models.Tool{{Name: "fetch_items"}, {Name: "delete_items"}}, nil)
		}

		t.Run("Should keep only the pattern-allowed tools", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.NoError(t, err)
			if assert.Len(t, agentContext.MCPTools, 1) {
				for _, tools := range agentContext.MCPTools {
					assert.Equal(t, []string{"fetch_items"}, suite.toolNames(tools))
				}
			}
		})
	})

	t.Run("Given multiple MCP connections", func(t *testing.T) {
		t.Parallel()

		connA := *model_builders.NewMCPConnectionBuilder().WithName("alpha").Build()
		connB := *model_builders.NewMCPConnectionBuilder().WithName("beta").Build()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectLoadedAgent(connA, connB)
			suite.expectNoHeaderAuth()
			suite.mockMcpRequester.EXPECT().
				ListTools(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, conn *models.MCPConnection) ([]*models.Tool, error) {
					return []*models.Tool{{Name: conn.Name + "_tool"}}, nil
				}).Times(2)
		}

		t.Run("Should list every connection's tools whatever order they complete in", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.NoError(t, err)
			toolsByConnection := map[string][]string{}
			for conn, tools := range agentContext.MCPTools {
				toolsByConnection[conn.Name] = suite.toolNames(tools)
			}
			assert.Equal(t, map[string][]string{"alpha": {"alpha_tool"}, "beta": {"beta_tool"}}, toolsByConnection)
		})
	})

	t.Run("Given the self tool registry exposes a tool", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectLoadedAgent()
		}

		// No ListTools expectation: self tools are never listed over MCP.
		t.Run("Should return it as a self tool, not an MCP tool", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t, withSelfTools(&models.Tool{Name: "get_identity"}))
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.NoError(t, err)
			assert.Empty(t, agentContext.MCPTools)
			assert.Equal(t, []string{"get_identity"}, suite.toolNames(agentContext.SelfTools))
		})
	})

	t.Run("Given no self tool is registered", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectLoadedAgent()
		}

		t.Run("Should return no self tools", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t)
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.NoError(t, err)
			assert.Empty(t, agentContext.SelfTools)
		})
	})

	t.Run("Given a stored row disables a registered self tool", func(t *testing.T) {
		t.Parallel()

		disabledRow := *model_builders.NewSelfToolBuilder().WithName("run_command").WithEnabled(false).Build()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectLoadedAgent()
		}

		t.Run("Should leave the disabled tool out of the self tools", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t,
				withSelfTools(&models.Tool{Name: "get_identity"}, &models.Tool{Name: "run_command"}),
				withStoredSelfTools([]models.SelfTool{disabledRow}),
				withDefaultEnabled(map[string]bool{"get_identity": true, "run_command": true}))
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.NoError(t, err)
			assert.Equal(t, []string{"get_identity"}, suite.toolNames(agentContext.SelfTools))
		})
	})

	t.Run("Given a registered self tool has no stored row", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.expectLoadedAgent()
		}

		t.Run("Should enable each tool by its registry default", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t,
				withSelfTools(&models.Tool{Name: "get_identity"}, &models.Tool{Name: "run_command"}),
				withDefaultEnabled(map[string]bool{"get_identity": true, "run_command": false}))
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			assert.NoError(t, err)
			assert.Equal(t, []string{"get_identity"}, suite.toolNames(agentContext.SelfTools))
		})
	})

	t.Run("Given a minted agent with guidance, addresses, an LLM connection and tools", func(t *testing.T) {
		t.Parallel()

		agent := model_builders.NewAgentBuilder().Build()
		llmConnection := model_builders.NewLLMConnectionBuilder().Build()
		mcpConnection := *model_builders.NewMCPConnectionBuilder().WithName("inventory").WithHeaderAuthKeys(nil).Build()
		addresses := map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"}

		initSuite := func(suite *WhenLoadingAgentContextTestingSuite) {
			suite.mockAgentResolver.EXPECT().Get(gomock.Any()).Return(agent, nil)
			suite.mockLLMConnectionRepository.EXPECT().GetByAgentId(gomock.Any(), agent.Id).Return(llmConnection, nil)
			suite.expectMCPConnections(mcpConnection)
			suite.mockMcpRequester.EXPECT().
				ListTools(gomock.Any(), gomock.Any()).
				Return([]*models.Tool{{Name: "fetch_items"}}, nil)
			suite.expectGuidance("answer concisely")
			suite.expectAddresses(addresses)
		}

		t.Run("Should return all of it as the agent context", func(t *testing.T) {
			t.Parallel()

			suite := WhenLoadingAgentContextBeforeEach(t, withSelfTools(&models.Tool{Name: "get_identity"}))
			initSuite(suite)

			agentContext, err := suite.sut.Load(ctx)

			if assert.NoError(t, err) {
				assert.Same(t, agent, agentContext.Agent)
				assert.Same(t, llmConnection, agentContext.LLMConnection)
				assert.Equal(t, "answer concisely", agentContext.Guidance)
				assert.Equal(t, addresses, agentContext.Addresses)
				assert.Equal(t, []string{"get_identity"}, suite.toolNames(agentContext.SelfTools))
				if assert.Len(t, agentContext.MCPTools, 1) {
					for conn, tools := range agentContext.MCPTools {
						assert.Equal(t, "inventory", conn.Name)
						assert.Equal(t, []string{"fetch_items"}, suite.toolNames(tools))
					}
				}
			}
		})
	})
}
