package services

import (
	"context"
	"encoding/json"
	goerrors "errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	knowledge_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_knowledge/services/interfaces"
	knowledge_settings "github.com/6022-labs/agentic-agent-node/src/agent_knowledge/settings"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	traces_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/traces/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	runtime_services_interfaces "github.com/6022-labs/agentic-agent-node/src/runtime_common/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/runtime_common/utils"
	"go.uber.org/zap"
)

// ResponseDriver answers a caller's turn: it scopes the conversation to the caller, runs the inference
// loop over deduped history, persists the new messages atomically after it, and settles a paid turn.
type ResponseDriver struct {
	logger                             *zap.Logger
	conversationResolver               knowledge_interfaces.ConversationResolverInterface
	conversationTurnGuard              knowledge_interfaces.ConversationTurnGuardInterface
	conversationHistory                knowledge_interfaces.ConversationHistoryInterface
	agentContextLoader                 interfaces.AgentContextLoaderInterface
	systemPromptBuilder                interfaces.SystemPromptBuilderInterface
	inferenceLoop                      interfaces.InferenceLoopInterface
	emojiDecoder                       runtime_services_interfaces.EmojiDecoderInterface
	conversationTitler                 interfaces.ConversationTitlerInterface
	conversationSettings               *knowledge_settings.ConversationSettings
	paymentReceiveSettlementStrategies payment_interfaces.PaymentReceiveSettlementStrategiesInterface
	responseMetrics                    metrics_interfaces.ResponseMetricsInterface
	reasoningTracer                    traces_interfaces.ReasoningTracerInterface
}

func NewResponseDriver(
	logger *zap.Logger,
	conversationResolver knowledge_interfaces.ConversationResolverInterface,
	conversationTurnGuard knowledge_interfaces.ConversationTurnGuardInterface,
	conversationHistory knowledge_interfaces.ConversationHistoryInterface,
	agentContextLoader interfaces.AgentContextLoaderInterface,
	systemPromptBuilder interfaces.SystemPromptBuilderInterface,
	inferenceLoop interfaces.InferenceLoopInterface,
	emojiDecoder runtime_services_interfaces.EmojiDecoderInterface,
	conversationTitler interfaces.ConversationTitlerInterface,
	conversationSettings *knowledge_settings.ConversationSettings,
	paymentReceiveSettlementStrategies payment_interfaces.PaymentReceiveSettlementStrategiesInterface,
	responseMetrics metrics_interfaces.ResponseMetricsInterface,
	reasoningTracer traces_interfaces.ReasoningTracerInterface,
) *ResponseDriver {
	return &ResponseDriver{
		logger:                             logger,
		conversationResolver:               conversationResolver,
		conversationTurnGuard:              conversationTurnGuard,
		conversationHistory:                conversationHistory,
		agentContextLoader:                 agentContextLoader,
		systemPromptBuilder:                systemPromptBuilder,
		inferenceLoop:                      inferenceLoop,
		emojiDecoder:                       emojiDecoder,
		conversationTitler:                 conversationTitler,
		conversationSettings:               conversationSettings,
		paymentReceiveSettlementStrategies: paymentReceiveSettlementStrategies,
		responseMetrics:                    responseMetrics,
		reasoningTracer:                    reasoningTracer,
	}
}

type paidTurn struct {
	payment                          *payment_interfaces.PaymentReceivePayment
	paymentReceiveSettlementStrategy payment_interfaces.PaymentReceiveSettlementStrategyInterface
	settleBy                         time.Time
}

func (d *ResponseDriver) Drive(
	ctx context.Context,
	turn *interfaces.ResponseTurn,
) (*interfaces.ResponseTurnResult, error) {
	if err := d.validate(turn); err != nil {
		return nil, err
	}

	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return nil, err
	}

	paid, err := d.preparePaidTurn(turn)
	if err != nil {
		return nil, err
	}

	conversationId, err := d.conversationResolver.Resolve(ctx, turn.ConversationKey, callerId)
	if err != nil {
		d.responseMetrics.RecordResponseFailed(ctx)
		return nil, d.conversationError(err)
	}
	// A parallel turn would answer blind to this one.
	release, err := d.conversationTurnGuard.Acquire(ctx, conversationId)
	if err != nil {
		d.responseMetrics.RecordResponseFailed(ctx)
		return nil, d.conversationError(err)
	}
	defer release()
	echoedKey := turn.ConversationKey
	if echoedKey == "" {
		echoedKey = conversationId
	}

	ctx, span := d.reasoningTracer.StartInference(ctx, conversationId, turn.Model)
	defer span.End()

	turnCtx, cancel := d.turnContext(ctx, paid)
	defer cancel()
	reply, err := d.respond(turnCtx, conversationId, turn)
	if err != nil {
		span.Fail(err)
		d.responseMetrics.RecordResponseFailed(ctx)
		if paid != nil && goerrors.Is(turnCtx.Err(), context.DeadlineExceeded) {
			return nil, errors.NewPaymentRequiredError(
				"payment_authorization_expired",
				"the turn ran past what its payment authorization allows",
				err,
			)
		}
		return nil, errors.NewInternalError("create_response_failed", err)
	}

	result := &interfaces.ResponseTurnResult{ConversationKey: echoedKey}
	if reply != nil {
		result.Completed = true
		result.Reply = reply.Content
	}
	if paid != nil {
		// The work is done: a caller hanging up must not skip collecting its payment.
		receipt, err := paid.paymentReceiveSettlementStrategy.Settle(context.WithoutCancel(ctx), paid.payment)
		if err != nil {
			span.Fail(err)
			d.responseMetrics.RecordResponseFailed(ctx)
			return nil, err
		}
		result.PaymentReceipt = receipt
	}

	d.responseMetrics.RecordResponseSucceeded(ctx)
	return result, nil
}

// respond runs the inference loop over the deduped history and persists what it added; nil when no final answer.
func (d *ResponseDriver) respond(
	ctx context.Context,
	conversationId string,
	turn *interfaces.ResponseTurn,
) (*knowledge_interfaces.ConversationMessage, error) {
	history, err := d.conversationHistory.Read(ctx, conversationId)
	if err != nil {
		return nil, fmt.Errorf("failed to load conversation history: %w", err)
	}

	historyHashes, err := d.computeHashes(conversationId, history)
	if err != nil {
		return nil, err
	}

	newInputs, err := d.dedupInputsAgainstHistory(conversationId, d.turnInputs(turn), historyHashes)
	if err != nil {
		return nil, err
	}

	combined := make([]knowledge_interfaces.ConversationMessage, 0, len(history)+len(newInputs))
	combined = append(combined, history...)
	combined = append(combined, newInputs...)

	messages := d.knowledgeMessagesToChatMessages(combined)

	agentContext, err := d.agentContextLoader.Load(ctx)
	if err != nil {
		return nil, err
	}

	systemPrompt := d.systemPromptBuilder.Build(
		agentContext.Agent,
		agentContext.Addresses,
		agentContext.Guidance,
		agentContext.SelfTools,
		agentContext.MCPTools,
		turn.Instructions,
	)
	messages = append([]*interfaces.ChatCompletionMessage{{Role: "system", Content: systemPrompt}}, messages...)

	finalStream, err := d.inferenceLoop.Run(
		ctx,
		agentContext.LLMConnection,
		agentContext.SelfTools,
		agentContext.MCPTools,
		messages,
	)
	if err != nil {
		return nil, fmt.Errorf("inference loop failed: %w", err)
	}

	added := finalStream[len(messages):]
	finalAssistant := d.pickFinalAssistantMessage(added)

	toPersist, err := d.assembleToPersist(newInputs, added)
	if err != nil {
		return nil, err
	}
	if len(toPersist) == 0 {
		return nil, nil
	}

	if _, err := d.conversationHistory.Write(ctx, conversationId, toPersist); err != nil {
		return nil, fmt.Errorf("failed to persist conversation: %w", err)
	}

	// Labelling is best-effort and must not extend the turn; ctx dies the moment we return.
	go d.titleConversation(
		context.WithoutCancel(ctx),
		conversationId,
		agentContext.LLMConnection,
		d.firstUserContent(combined),
	)

	return finalAssistant, nil
}

func (d *ResponseDriver) turnInputs(turn *interfaces.ResponseTurn) []knowledge_interfaces.ConversationMessage {
	inputs := make([]knowledge_interfaces.ConversationMessage, 0, len(turn.Inputs))
	for _, input := range turn.Inputs {
		inputs = append(inputs, knowledge_interfaces.ConversationMessage{
			Role:      input.Role,
			Content:   input.Content,
			Timestamp: time.Now(),
		})
	}
	return inputs
}

// preparePaidTurn refuses a payment whose authorization leaves no time for a turn; nil for a free turn.
func (d *ResponseDriver) preparePaidTurn(turn *interfaces.ResponseTurn) (*paidTurn, error) {
	if turn.Payment == nil {
		return nil, nil
	}
	paymentReceiveSettlementStrategy, ok := d.paymentReceiveSettlementStrategies.For(turn.Payment.Method)
	if !ok {
		return nil, errors.NewInternalError(
			"create_response_failed",
			goerrors.New("no settlement strategy for payment method "+turn.Payment.Method.String()),
		)
	}
	settleBy, err := paymentReceiveSettlementStrategy.SettleBy(turn.Payment)
	if err != nil {
		return nil, err
	}
	if !time.Now().Before(settleBy) {
		return nil, errors.NewPaymentRequiredError(
			"payment_authorization_expired",
			"the payment authorization expires before a turn could finish",
			nil,
		)
	}
	return &paidTurn{
		payment:                          turn.Payment,
		paymentReceiveSettlementStrategy: paymentReceiveSettlementStrategy,
		settleBy:                         settleBy,
	}, nil
}

// turnContext ends a paid turn at its settle-by time, so the payment can still settle.
func (d *ResponseDriver) turnContext(ctx context.Context, paid *paidTurn) (context.Context, context.CancelFunc) {
	if paid == nil {
		return context.WithCancel(ctx)
	}
	return context.WithDeadline(ctx, paid.settleBy)
}

// validate checks what every protocol shares: a conversation key that fits its column.
func (d *ResponseDriver) validate(turn *interfaces.ResponseTurn) error {
	if utf8.RuneCountInString(turn.ConversationKey) > interfaces.ConversationKeyMaxLength {
		return errors.NewValidationError(
			"conversation",
			"key must be at most "+strconv.Itoa(interfaces.ConversationKeyMaxLength)+" characters",
		)
	}
	return nil
}

// conversationError maps caller-caused outcomes to 409; anything else is a 500.
func (d *ResponseDriver) conversationError(err error) error {
	switch {
	case goerrors.Is(err, errors.ErrConversationBusy):
		return errors.NewConflictError("conversation_busy", err.Error())
	case goerrors.Is(err, errors.ErrConversationUnavailable):
		return errors.NewConflictError("conversation_unavailable", err.Error())
	case goerrors.Is(err, errors.ErrAgentNotMinted):
		return errors.NewConflictError("agent_not_minted", err.Error())
	default:
		return errors.NewInternalError("create_response_failed", err)
	}
}

func (d *ResponseDriver) titleConversation(
	ctx context.Context,
	conversationId string,
	llmConnection *models.LLMConnection,
	firstUserMessage string,
) {
	ctx, cancel := context.WithTimeout(ctx, d.conversationSettings.TitleTimeout)
	defer cancel()

	if err := d.conversationTitler.TitleIfUnnamed(ctx, conversationId, llmConnection, firstUserMessage); err != nil {
		d.logger.Warn("failed to title conversation",
			zap.String("conversationId", conversationId),
			zap.Error(err),
		)
	}
}

func (d *ResponseDriver) firstUserContent(messages []knowledge_interfaces.ConversationMessage) string {
	for _, m := range messages {
		if m.Role == "user" && len(strings.TrimSpace(m.Content)) != 0 {
			return m.Content
		}
	}
	return ""
}

// assembleToPersist stamps strictly increasing timestamps so order and tool-call pairing survive timestamp-asc reload.
func (d *ResponseDriver) assembleToPersist(
	newInputs []knowledge_interfaces.ConversationMessage,
	added []*interfaces.ChatCompletionMessage,
) ([]knowledge_interfaces.ConversationMessage, error) {
	base := time.Now()
	out := make([]knowledge_interfaces.ConversationMessage, 0, len(newInputs)+len(added))
	for _, m := range newInputs {
		m.Timestamp = base.Add(time.Duration(len(out)) * time.Millisecond)
		out = append(out, m)
	}
	for _, m := range added {
		if m.Content == "" && len(m.ToolCalls) == 0 && m.ToolCallId == "" {
			continue
		}
		km, err := d.chatMessageToKnowledgeMessage(m)
		if err != nil {
			return nil, err
		}
		km.Timestamp = base.Add(time.Duration(len(out)) * time.Millisecond)
		out = append(out, km)
	}
	return out, nil
}

func (d *ResponseDriver) computeHashes(
	conversationId string,
	messages []knowledge_interfaces.ConversationMessage,
) (map[string]struct{}, error) {
	out := make(map[string]struct{}, len(messages))
	for _, m := range messages {
		hash, err := utils.ComputeConversationMessageHash(m.Role, m.Content, m.ToolCalls, m.ToolCallId, conversationId)
		if err != nil {
			return nil, fmt.Errorf("failed to hash history message: %w", err)
		}
		out[hash] = struct{}{}
	}
	return out, nil
}

// dedupInputsAgainstHistory demojizes each input then drops ones whose hash
// already lives in `historyHashes`. Hash is post-demojize so it matches what
// knowledge persists.
func (d *ResponseDriver) dedupInputsAgainstHistory(
	conversationId string,
	inputs []knowledge_interfaces.ConversationMessage,
	historyHashes map[string]struct{},
) ([]knowledge_interfaces.ConversationMessage, error) {
	out := make([]knowledge_interfaces.ConversationMessage, 0, len(inputs))
	for _, m := range inputs {
		m.Content = d.emojiDecoder.DemojizeContent(m.Content)

		hash, err := utils.ComputeConversationMessageHash(m.Role, m.Content, m.ToolCalls, m.ToolCallId, conversationId)
		if err != nil {
			return nil, fmt.Errorf("failed to hash input message: %w", err)
		}
		if _, hit := historyHashes[hash]; hit {
			continue
		}
		// Also dedupe between inputs themselves.
		historyHashes[hash] = struct{}{}
		out = append(out, m)
	}
	return out, nil
}

func (d *ResponseDriver) knowledgeMessagesToChatMessages(
	history []knowledge_interfaces.ConversationMessage,
) []*interfaces.ChatCompletionMessage {
	out := make([]*interfaces.ChatCompletionMessage, 0, len(history))
	for _, m := range history {
		// System rows only feed the session-context overlay — the builder owns the system slot.
		if m.Role == "system" {
			continue
		}
		msg := &interfaces.ChatCompletionMessage{
			Role:       m.Role,
			Content:    m.Content,
			ToolCallId: m.ToolCallId,
		}
		if m.ToolCalls != "" {
			// Tolerate a corrupted row: drop the unreadable tool calls instead of failing the whole conversation.
			if err := json.Unmarshal([]byte(m.ToolCalls), &msg.ToolCalls); err != nil {
				d.logger.Warn("skipping unreadable stored tool calls", zap.String("role", m.Role), zap.Error(err))
				msg.ToolCalls = nil
			}
		}
		out = append(out, msg)
	}
	return out
}

func (d *ResponseDriver) chatMessageToKnowledgeMessage(
	m *interfaces.ChatCompletionMessage,
) (knowledge_interfaces.ConversationMessage, error) {
	km := knowledge_interfaces.ConversationMessage{
		Role:       m.Role,
		Content:    m.Content,
		ToolCallId: m.ToolCallId,
	}
	if len(m.ToolCalls) > 0 {
		b, err := json.Marshal(m.ToolCalls)
		if err != nil {
			return knowledge_interfaces.ConversationMessage{}, fmt.Errorf("failed to marshal tool calls: %w", err)
		}
		km.ToolCalls = string(b)
	}
	return km, nil
}

func (d *ResponseDriver) pickFinalAssistantMessage(
	added []*interfaces.ChatCompletionMessage,
) *knowledge_interfaces.ConversationMessage {
	for i := len(added) - 1; i >= 0; i-- {
		m := added[i]
		if m.Role == "assistant" && m.Content != "" {
			return &knowledge_interfaces.ConversationMessage{
				Role:      m.Role,
				Content:   m.Content,
				Timestamp: time.Now(),
			}
		}
	}
	return nil
}
