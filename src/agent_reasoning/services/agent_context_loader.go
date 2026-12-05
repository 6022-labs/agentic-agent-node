package services

import (
	"context"
	"fmt"

	identity_models "github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	identity_repositories "github.com/6022-labs/agentic-agent-node/src/agent_identity/repositories"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/repositories"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	traces_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/traces/interfaces"
	reasoning_utils "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/utils"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

// AgentContextLoader reads everything the agent brings to a response, MCP tools listed concurrently.
type AgentContextLoader struct {
	logger                     *zap.Logger
	agentResolver              identity_interfaces.AgentResolverInterface
	agentAddressRepository     identity_repositories.AgentAddressRepositoryInterface
	llmConnectionRepository    repositories.LLMConnectionRepositoryInterface
	agentGuidanceRepository    repositories.AgentGuidanceRepositoryInterface
	mcpConnectionRepository    repositories.MCPConnectionRepositoryInterface
	mcpHeaderAuthSecretStorage interfaces.MCPHeaderAuthSecretStorageInterface
	mcpRequester               interfaces.McpRequesterInterface
	selfToolRegistry           interfaces.SelfToolRegistryInterface
	selfToolRepository         repositories.SelfToolRepositoryInterface
	reasoningTracer            traces_interfaces.ReasoningTracerInterface
}

func NewAgentContextLoader(
	logger *zap.Logger,
	agentResolver identity_interfaces.AgentResolverInterface,
	agentAddressRepository identity_repositories.AgentAddressRepositoryInterface,
	llmConnectionRepository repositories.LLMConnectionRepositoryInterface,
	agentGuidanceRepository repositories.AgentGuidanceRepositoryInterface,
	mcpConnectionRepository repositories.MCPConnectionRepositoryInterface,
	mcpHeaderAuthSecretStorage interfaces.MCPHeaderAuthSecretStorageInterface,
	mcpRequester interfaces.McpRequesterInterface,
	selfToolRegistry interfaces.SelfToolRegistryInterface,
	selfToolRepository repositories.SelfToolRepositoryInterface,
	reasoningTracer traces_interfaces.ReasoningTracerInterface,
) *AgentContextLoader {
	return &AgentContextLoader{
		logger:                     logger,
		agentResolver:              agentResolver,
		agentAddressRepository:     agentAddressRepository,
		llmConnectionRepository:    llmConnectionRepository,
		agentGuidanceRepository:    agentGuidanceRepository,
		mcpConnectionRepository:    mcpConnectionRepository,
		mcpHeaderAuthSecretStorage: mcpHeaderAuthSecretStorage,
		mcpRequester:               mcpRequester,
		selfToolRegistry:           selfToolRegistry,
		selfToolRepository:         selfToolRepository,
		reasoningTracer:            reasoningTracer,
	}
}

func (l *AgentContextLoader) Load(ctx context.Context) (*interfaces.AgentContext, error) {
	agent, err := l.loadAgent(ctx)
	if err != nil {
		return nil, err
	}

	llmConnection, err := l.loadLLMConnection(ctx, agent.Id)
	if err != nil {
		return nil, err
	}

	mcpConnections, err := l.loadMCPConnections(ctx, agent.Id)
	if err != nil {
		return nil, err
	}

	mcpTools, err := l.mcpConnectionsToTools(ctx, mcpConnections)
	if err != nil {
		return nil, err
	}

	selfTools, err := l.loadSelfTools(ctx, agent.Id)
	if err != nil {
		return nil, err
	}

	guidance, err := l.loadGuidance(ctx, agent.Id)
	if err != nil {
		return nil, err
	}

	addresses, err := l.agentAddressRepository.GetAllByAgentId(ctx, agent.Id)
	if err != nil {
		return nil, fmt.Errorf("failed to load agent addresses: %w", err)
	}

	return &interfaces.AgentContext{
		Agent:         agent,
		Addresses:     addresses,
		LLMConnection: llmConnection,
		Guidance:      guidance,
		SelfTools:     selfTools,
		MCPTools:      mcpTools,
	}, nil
}

func (l *AgentContextLoader) loadAgent(ctx context.Context) (*identity_models.Agent, error) {
	agent, err := l.agentResolver.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load agent identity: %w", err)
	}
	if agent == nil {
		return nil, apperrors.ErrAgentNotInitialized
	}
	return agent, nil
}

func (l *AgentContextLoader) loadLLMConnection(ctx context.Context, agentId uuid.UUID) (*models.LLMConnection, error) {
	llmConnection, err := l.llmConnectionRepository.GetByAgentId(ctx, agentId)
	if err != nil {
		return nil, fmt.Errorf("failed to load llm connection: %w", err)
	}
	if llmConnection == nil {
		return nil, interfaces.ErrLLMConnectionNotConfigured
	}
	return llmConnection, nil
}

func (l *AgentContextLoader) loadGuidance(ctx context.Context, agentId uuid.UUID) (string, error) {
	guidance, err := l.agentGuidanceRepository.GetByAgentId(ctx, agentId)
	if err != nil {
		return "", fmt.Errorf("failed to load agent guidance: %w", err)
	}
	if guidance == nil {
		return "", nil
	}
	return guidance.Content, nil
}

func (l *AgentContextLoader) mcpConnectionsToTools(
	ctx context.Context,
	mcpConnections []*models.MCPConnection,
) (map[*models.MCPConnection][]*models.Tool, error) {
	perConnectionTools := make([][]*models.Tool, len(mcpConnections))

	group, groupCtx := errgroup.WithContext(ctx)
	for i, conn := range mcpConnections {
		group.Go(func() error {
			tools, err := l.mcpConnectionToTools(groupCtx, conn)
			if err != nil {
				return err
			}
			perConnectionTools[i] = tools
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}

	mcpTools := make(map[*models.MCPConnection][]*models.Tool, len(mcpConnections))
	for i, conn := range mcpConnections {
		mcpTools[conn] = perConnectionTools[i]
	}
	return mcpTools, nil
}

func (l *AgentContextLoader) mcpConnectionToTools(
	ctx context.Context,
	conn *models.MCPConnection,
) ([]*models.Tool, error) {
	ctx, span := l.reasoningTracer.StartListTools(ctx, conn.Name)
	defer span.End()

	tools, err := l.mcpRequester.ListTools(ctx, conn)
	if err != nil {
		span.Fail(err)
		return nil, fmt.Errorf("failed to list tools for mcp connection %q: %w", conn.Name, err)
	}
	allowedTools, invalidPatterns := reasoning_utils.FilterToolsByPatterns(tools, conn.AllowedToolPatterns)
	if len(invalidPatterns) > 0 {
		l.logger.Warn("ignoring uncompilable allowed-tool patterns",
			zap.String("mcpConnection", conn.Name),
			zap.Strings("patterns", invalidPatterns),
		)
	}

	return allowedTools, nil
}

func (l *AgentContextLoader) loadMCPConnections(
	ctx context.Context,
	agentId uuid.UUID,
) ([]*models.MCPConnection, error) {
	raw, err := l.mcpConnectionRepository.ListByAgentId(ctx, agentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list mcp connections: %w", err)
	}

	out := make([]*models.MCPConnection, 0, len(raw))
	for i := range raw {
		c := raw[i]
		c.HeaderAuth = make(map[string]string, len(c.HeaderAuthKeys))
		for _, key := range c.HeaderAuthKeys {
			value, found, err := l.mcpHeaderAuthSecretStorage.GetValue(ctx, c.Id, string(key))
			if err != nil {
				return nil, fmt.Errorf("failed to load header auth %q for mcp connection %q: %w", key, c.Name, err)
			}
			if found {
				c.HeaderAuth[string(key)] = value
			}
		}
		out = append(out, &c)
	}
	return out, nil
}

func (l *AgentContextLoader) loadSelfTools(ctx context.Context, agentId uuid.UUID) ([]*models.Tool, error) {
	rows, err := l.selfToolRepository.ListByAgentId(ctx, agentId)
	if err != nil {
		return nil, fmt.Errorf("failed to list self tools: %w", err)
	}

	enabledByName := make(map[string]bool, len(rows))
	for _, row := range rows {
		enabledByName[row.Name] = row.Enabled
	}

	defaultEnabled := l.selfToolRegistry.ListDefaultEnabled()

	definitions := l.selfToolRegistry.ListTools()
	out := make([]*models.Tool, 0, len(definitions))
	for _, definition := range definitions {
		enabled, found := enabledByName[definition.Name]
		if !found {
			enabled = defaultEnabled[definition.Name]
		}
		if enabled {
			out = append(out, definition)
		}
	}
	return out, nil
}
