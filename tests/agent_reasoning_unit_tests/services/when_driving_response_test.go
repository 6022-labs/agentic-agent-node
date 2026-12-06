package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	identity_enums "github.com/6022-labs/agentic-agent-node/src/agent_identity/models/enums"
	knowledge_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_knowledge/services/interfaces"
	knowledge_settings "github.com/6022-labs/agentic-agent-node/src/agent_knowledge/settings"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	traces_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/traces/interfaces"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/runtime_common/utils"
	knowledge_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_knowledge_mocks/services_mocks/interfaces_mocks"
	payment_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/services_mocks/interfaces_mocks"
	metrics_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/metrics_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/services_mocks/interfaces_mocks"
	traces_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/traces_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	runtime_services_mocks "github.com/6022-labs/agentic-agent-node/tests/runtime_common_mocks/services_mocks/interfaces_mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

const builtSystemPrompt = "BUILT SYSTEM PROMPT"

var (
	turnCallerId  = strings.ToLower(common_tests.RandomEthAddress().Hex())
	turnCallerCtx = helpers.ContextWithCallerId(context.Background(), turnCallerId)
)

type inferenceLoopRun = func(
	context.Context,
	*models.LLMConnection,
	[]*models.Tool,
	map[*models.MCPConnection][]*models.Tool,
	[]*interfaces.ChatCompletionMessage,
) ([]*interfaces.ChatCompletionMessage, error)

type conversationWrite = func(
	context.Context,
	string,
	[]knowledge_interfaces.ConversationMessage,
) ([]knowledge_interfaces.ConversationMessage, error)

type WhenDrivingResponseTestingSuite struct {
	sut *services.ResponseDriver

	agentContext *interfaces.AgentContext

	mockConversationResolver             *knowledge_interfaces_mocks.MockConversationResolverInterface
	mockConversationTurnGuard            *knowledge_interfaces_mocks.MockConversationTurnGuardInterface
	mockConversationHistory              *knowledge_interfaces_mocks.MockConversationHistoryInterface
	mockAgentContextLoader               *interfaces_mocks.MockAgentContextLoaderInterface
	mockSystemPromptBuilder              *interfaces_mocks.MockSystemPromptBuilderInterface
	mockInferenceLoop                    *interfaces_mocks.MockInferenceLoopInterface
	mockEmojiDecoder                     *runtime_services_mocks.MockEmojiDecoderInterface
	mockPaymentReceiveSettlementStrategy *payment_interfaces_mocks.MockPaymentReceiveSettlementStrategyInterface
	mockResponseMetrics                  *metrics_interfaces_mocks.MockResponseMetricsInterface
}

func WhenDrivingResponseBeforeEach(t *testing.T) *WhenDrivingResponseTestingSuite {
	mockController := gomock.NewController(t)

	mockConversationResolver := knowledge_interfaces_mocks.NewMockConversationResolverInterface(mockController)
	mockConversationHistory := knowledge_interfaces_mocks.NewMockConversationHistoryInterface(mockController)
	mockAgentContextLoader := interfaces_mocks.NewMockAgentContextLoaderInterface(mockController)
	mockSystemPromptBuilder := interfaces_mocks.NewMockSystemPromptBuilderInterface(mockController)
	mockInferenceLoop := interfaces_mocks.NewMockInferenceLoopInterface(mockController)
	mockEmojiDecoder := runtime_services_mocks.NewMockEmojiDecoderInterface(mockController)

	// Titling runs in a goroutine after the turn: allow it, never wait on it.
	mockConversationTitler := interfaces_mocks.NewMockConversationTitlerInterface(mockController)
	mockConversationTitler.EXPECT().
		TitleIfUnnamed(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil).
		AnyTimes()

	mockPaymentReceiveSettlementStrategy := payment_interfaces_mocks.NewMockPaymentReceiveSettlementStrategyInterface(
		mockController,
	)
	mockPaymentReceiveSettlementStrategies :=
		payment_interfaces_mocks.NewMockPaymentReceiveSettlementStrategiesInterface(mockController)
	mockPaymentReceiveSettlementStrategies.EXPECT().
		For(enums.PaymentMethodX402).
		Return(mockPaymentReceiveSettlementStrategy, true).
		AnyTimes()

	mockResponseMetrics := metrics_interfaces_mocks.NewMockResponseMetricsInterface(mockController)
	mockResponseMetrics.EXPECT().RecordResponseSucceeded(gomock.Any()).AnyTimes()

	mockSpan := traces_interfaces_mocks.NewMockSpan(mockController)
	mockSpan.EXPECT().Fail(gomock.Any()).AnyTimes()
	mockSpan.EXPECT().End().AnyTimes()

	mockReasoningTracer := traces_interfaces_mocks.NewMockReasoningTracerInterface(mockController)
	mockReasoningTracer.EXPECT().StartInference(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, _, _ string) (context.Context, traces_interfaces.Span) {
			return ctx, mockSpan
		}).AnyTimes()

	mcpConnection := model_builders.NewMCPConnectionBuilder().WithName("inventory").Build()

	mockConversationTurnGuard := knowledge_interfaces_mocks.NewMockConversationTurnGuardInterface(mockController)

	return &WhenDrivingResponseTestingSuite{
		sut: services.NewResponseDriver(
			zap.NewNop(),
			mockConversationResolver,
			mockConversationTurnGuard,
			mockConversationHistory,
			mockAgentContextLoader,
			mockSystemPromptBuilder,
			mockInferenceLoop,
			mockEmojiDecoder,
			mockConversationTitler,
			&knowledge_settings.ConversationSettings{TitleTimeout: 30 * time.Second},
			mockPaymentReceiveSettlementStrategies,
			mockResponseMetrics,
			mockReasoningTracer,
		),
		agentContext: &interfaces.AgentContext{
			Agent:         model_builders.NewAgentBuilder().Build(),
			Addresses:     map[identity_enums.AddressType]string{identity_enums.AddressTypeEvm: "0xabc"},
			LLMConnection: model_builders.NewLLMConnectionBuilder().Build(),
			Guidance:      "answer concisely",
			SelfTools:     []*models.Tool{{Name: "get_identity"}},
			MCPTools:      map[*models.MCPConnection][]*models.Tool{mcpConnection: {{Name: "fetch_items"}}},
		},
		mockConversationResolver:             mockConversationResolver,
		mockConversationTurnGuard:            mockConversationTurnGuard,
		mockConversationHistory:              mockConversationHistory,
		mockAgentContextLoader:               mockAgentContextLoader,
		mockSystemPromptBuilder:              mockSystemPromptBuilder,
		mockInferenceLoop:                    mockInferenceLoop,
		mockEmojiDecoder:                     mockEmojiDecoder,
		mockPaymentReceiveSettlementStrategy: mockPaymentReceiveSettlementStrategy,
		mockResponseMetrics:                  mockResponseMetrics,
	}
}

// expectOwnedKey resolves the key to itself and leases it.
func (s *WhenDrivingResponseTestingSuite) expectOwnedKey(conversationKey string) {
	s.expectResolvedKey(conversationKey)
	s.expectLease(conversationKey)
}

func (s *WhenDrivingResponseTestingSuite) expectLease(conversationId string) {
	s.mockConversationTurnGuard.EXPECT().Acquire(gomock.Any(), conversationId).Return(func() {}, nil)
}

// expectResolvedKey resolves the key to itself; the case sets the lease.
func (s *WhenDrivingResponseTestingSuite) expectResolvedKey(conversationKey string) {
	s.mockConversationResolver.EXPECT().
		Resolve(gomock.Any(), conversationKey, turnCallerId).
		Return(conversationKey, nil)
}

func (s *WhenDrivingResponseTestingSuite) expectDemojizePassthrough() {
	s.mockEmojiDecoder.EXPECT().DemojizeContent(gomock.Any()).
		DoAndReturn(func(content string) string { return content }).
		AnyTimes()
}

func (s *WhenDrivingResponseTestingSuite) expectHistory(
	conversationId string,
	history []knowledge_interfaces.ConversationMessage,
) {
	s.mockConversationHistory.EXPECT().Read(gomock.Any(), conversationId).Return(history, nil)
}

// expectPrompt loads the suite's agent context and builds the prompt from it with the given instructions.
func (s *WhenDrivingResponseTestingSuite) expectPrompt(instructions string) {
	s.mockAgentContextLoader.EXPECT().Load(gomock.Any()).Return(s.agentContext, nil)
	s.mockSystemPromptBuilder.EXPECT().
		Build(
			s.agentContext.Agent,
			s.agentContext.Addresses,
			s.agentContext.Guidance,
			s.agentContext.SelfTools,
			s.agentContext.MCPTools,
			instructions,
		).
		Return(builtSystemPrompt)
}

func (s *WhenDrivingResponseTestingSuite) expectLoop(run inferenceLoopRun) {
	s.mockInferenceLoop.EXPECT().
		Run(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(run)
}

func (s *WhenDrivingResponseTestingSuite) expectWrite(conversationId string, write conversationWrite) {
	s.mockConversationHistory.EXPECT().Write(gomock.Any(), conversationId, gomock.Any()).DoAndReturn(write)
}

// expectAnsweredTurn walks an empty conversation through the loop to the given reply, persisting it.
func (s *WhenDrivingResponseTestingSuite) expectAnsweredTurn(conversationId string, reply string) {
	s.expectDemojizePassthrough()
	s.expectHistory(conversationId, nil)
	s.expectPrompt("")
	s.expectLoop(s.answer(reply))
	s.expectWrite(conversationId, s.persist)
}

func (s *WhenDrivingResponseTestingSuite) answer(reply string) inferenceLoopRun {
	return func(
		_ context.Context,
		_ *models.LLMConnection,
		_ []*models.Tool,
		_ map[*models.MCPConnection][]*models.Tool,
		messages []*interfaces.ChatCompletionMessage,
	) ([]*interfaces.ChatCompletionMessage, error) {
		return append(messages, &interfaces.ChatCompletionMessage{Role: "assistant", Content: reply}), nil
	}
}

func (s *WhenDrivingResponseTestingSuite) persist(
	_ context.Context,
	_ string,
	messages []knowledge_interfaces.ConversationMessage,
) ([]knowledge_interfaces.ConversationMessage, error) {
	return messages, nil
}

func userTurn(conversationKey string, contents ...string) *interfaces.ResponseTurn {
	turn := &interfaces.ResponseTurn{ConversationKey: conversationKey}
	for _, content := range contents {
		turn.Inputs = append(turn.Inputs, interfaces.ResponseTurnInput{Role: "user", Content: content})
	}
	return turn
}

func paidTurn(conversationKey string) *interfaces.ResponseTurn {
	turn := userTurn(conversationKey, "hello")
	turn.Payment = &payment_interfaces.PaymentReceivePayment{
		Method:       enums.PaymentMethodX402,
		Payload:      json.RawMessage(`{"x402Version":2}`),
		Requirements: json.RawMessage(`{"network":"eip155:80002"}`),
	}
	return turn
}

func TestWhenDrivingResponse(t *testing.T) {
	t.Parallel()

	conversationKey := "conv-1"

	t.Run("Given a conversation key longer than the column", func(t *testing.T) {
		t.Parallel()

		t.Run(
			"Should return a ValidationError on the conversation field without touching dependencies",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenDrivingResponseBeforeEach(t)

				_, err := suite.sut.Drive(
					turnCallerCtx,
					userTurn(strings.Repeat("k", interfaces.ConversationKeyMaxLength+1), "hello"),
				)

				var validationErr *apperrors.ValidationError
				if assert.ErrorAs(t, err, &validationErr) {
					assert.Equal(t, "conversation", validationErr.Field)
				}
			},
		)
	})

	t.Run("Given no caller id", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return Unauthorized without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)

			_, err := suite.sut.Drive(context.Background(), userTurn(conversationKey, "hello"))

			var unauthorizedErr *apperrors.UnauthorizedError
			if assert.ErrorAs(t, err, &unauthorizedErr) {
				assert.Equal(t, "missing_caller_id", unauthorizedErr.Code)
			}
		})
	})

	t.Run("Given the conversation is out of the caller's view", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockConversationResolver.EXPECT().
				Resolve(gomock.Any(), conversationKey, turnCallerId).
				Return("", apperrors.ErrConversationUnavailable)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).AnyTimes()
		}

		t.Run("Should return the conversation_unavailable conflict", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			var conflictErr *apperrors.ConflictError
			if assert.ErrorAs(t, err, &conflictErr) {
				assert.Equal(t, "conversation_unavailable", conflictErr.Code)
			}
		})
	})

	t.Run("Given the agent is not minted yet", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockConversationResolver.EXPECT().
				Resolve(gomock.Any(), conversationKey, turnCallerId).
				Return("", apperrors.ErrAgentNotMinted)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).AnyTimes()
		}

		t.Run("Should return the agent_not_minted conflict", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			var conflictErr *apperrors.ConflictError
			if assert.ErrorAs(t, err, &conflictErr) {
				assert.Equal(t, "agent_not_minted", conflictErr.Code)
			}
		})
	})

	t.Run("Given another turn still answers in the conversation", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().SettleBy(gomock.Any()).
				Return(time.Now().Add(time.Minute), nil).
				AnyTimes()
			suite.expectResolvedKey(conversationKey)
			suite.mockConversationTurnGuard.EXPECT().
				Acquire(gomock.Any(), conversationKey).
				Return(nil, apperrors.ErrConversationBusy)
		}

		t.Run("Should return the conversation_busy conflict", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).AnyTimes()

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			var conflictErr *apperrors.ConflictError
			if assert.ErrorAs(t, err, &conflictErr) {
				assert.Equal(t, "conversation_busy", conflictErr.Code)
			}
		})

		// No history, loop or Settle expectation: reaching one fails.
		t.Run("Should neither answer nor settle a paid turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).AnyTimes()

			_, err := suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))

			var conflictErr *apperrors.ConflictError
			assert.ErrorAs(t, err, &conflictErr)
		})

		t.Run("Should record a failed response", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).Times(1)

			_, _ = suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))
		})
	})

	t.Run("Given leasing the conversation fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectResolvedKey(conversationKey)
			suite.mockConversationTurnGuard.EXPECT().
				Acquire(gomock.Any(), conversationKey).
				Return(nil, errors.New("db blew"))
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).AnyTimes()
		}

		t.Run("Should return an InternalError with create_response_failed", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "create_response_failed", internalErr.Code)
			}
		})
	})

	t.Run("Given the conversation resolver fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockConversationResolver.EXPECT().
				Resolve(gomock.Any(), conversationKey, turnCallerId).
				Return("", errors.New("db blew"))
		}

		t.Run("Should return an InternalError with create_response_failed", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).AnyTimes()

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "create_response_failed", internalErr.Code)
			}
		})

		t.Run("Should record a failed response", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).Times(1)

			_, _ = suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))
		})
	})

	t.Run("Given the history lookup fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.mockConversationHistory.EXPECT().
				Read(gomock.Any(), conversationKey).
				Return(nil, errors.New("db down"))
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).Times(1)
		}

		// No loader, loop or Write expectation: reaching them would fail the mock.
		t.Run("Should return an InternalError create_response_failed before loading the agent", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.Nil(t, result)
			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "create_response_failed", internalErr.Code)
				assert.ErrorContains(t, internalErr.Cause, "failed to load conversation history")
			}
		})
	})

	t.Run("Given the agent context fails to load", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			suite.mockAgentContextLoader.EXPECT().
				Load(gomock.Any()).
				Return(nil, interfaces.ErrLLMConnectionNotConfigured)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).Times(1)
		}

		// No loop or Write expectation: reaching them would fail the mock.
		t.Run("Should return an InternalError create_response_failed without running the loop", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.Nil(t, result)
			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "create_response_failed", internalErr.Code)
				assert.ErrorIs(t, internalErr.Cause, interfaces.ErrLLMConnectionNotConfigured)
			}
		})
	})

	t.Run("Given the inference loop fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectResolvedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			suite.expectPrompt("")
			suite.mockInferenceLoop.EXPECT().
				Run(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, errors.New("llm broke"))
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).Times(1)
		}

		// No Write expectation: nothing persists when the loop fails.
		t.Run(
			"Should return an InternalError carrying the loop failure without persisting anything",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenDrivingResponseBeforeEach(t)
				initSuite(suite)
				suite.expectLease(conversationKey)

				result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

				assert.Nil(t, result)
				var internalErr *apperrors.InternalError
				if assert.ErrorAs(t, err, &internalErr) {
					assert.Equal(t, "create_response_failed", internalErr.Code)
					assert.ErrorContains(t, internalErr.Cause, "llm broke")
				}
			},
		)

		t.Run("Should release the conversation's lease", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			var releases int
			suite.mockConversationTurnGuard.EXPECT().
				Acquire(gomock.Any(), conversationKey).
				Return(func() { releases++ }, nil)

			_, _ = suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.Equal(t, 1, releases)
		})
	})

	t.Run("Given persisting the conversation fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			suite.expectPrompt("")
			suite.expectLoop(suite.answer("ok"))
			suite.mockConversationHistory.EXPECT().
				Write(gomock.Any(), conversationKey, gomock.Any()).
				Return(nil, errors.New("db down"))
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).Times(1)
		}

		t.Run("Should return an InternalError carrying the persistence failure", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.Nil(t, result)
			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "create_response_failed", internalErr.Code)
				assert.ErrorContains(t, internalErr.Cause, "failed to persist conversation")
			}
		})
	})

	t.Run("Given no conversation key", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockConversationResolver.EXPECT().
				Resolve(gomock.Any(), "", turnCallerId).
				Return("fresh-id", nil)
			suite.expectLease("fresh-id")
			suite.expectAnsweredTurn("fresh-id", "hi")
		}

		t.Run("Should echo the resolver's session as the conversation key", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn("", "hi"))

			assert.NoError(t, err)
			assert.Equal(t, "fresh-id", result.ConversationKey)
		})

	})

	t.Run("Given a multibyte conversation key of exactly the maximum length", func(t *testing.T) {
		t.Parallel()

		longKey := strings.Repeat("é", interfaces.ConversationKeyMaxLength)

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(longKey)
			suite.expectAnsweredTurn(longKey, "hi")
		}

		t.Run("Should accept the key and answer the turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(longKey, "hello"))

			assert.NoError(t, err)
			assert.True(t, result.Completed)
		})
	})

	t.Run("Given a caller id", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			suite.expectPrompt("")
			suite.mockInferenceLoop.EXPECT().
				Run(
					gomock.Cond(func(loopCtx context.Context) bool {
						callerId, ok := helpers.CallerIdFromContext(loopCtx)
						return ok && callerId == turnCallerId
					}),
					gomock.Any(),
					gomock.Any(),
					gomock.Any(),
					gomock.Any(),
				).
				DoAndReturn(suite.answer("ok"))
			suite.expectWrite(conversationKey, suite.persist)
		}

		t.Run("Should keep the caller id in the inference loop's context", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
		})
	})

	t.Run("Given a loaded agent context", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			// The Build expectation asserts the prompt is built from the agent context.
			suite.expectPrompt("")
			suite.mockInferenceLoop.EXPECT().
				Run(
					gomock.Any(),
					suite.agentContext.LLMConnection,
					suite.agentContext.SelfTools,
					suite.agentContext.MCPTools,
					gomock.Any(),
				).
				DoAndReturn(suite.answer("ok"))
			suite.expectWrite(conversationKey, suite.persist)
		}

		t.Run("Should build the prompt from it and run the loop on its LLM connection and tools", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
		})
	})

	t.Run("Given inputs contain unicode emoji that match a demojized history entry", func(t *testing.T) {
		t.Parallel()

		stored := knowledge_interfaces.ConversationMessage{Role: "user", Content: "hi :fire:"}

		// Sanity: the hash of the demojized input matches the stored one.
		storedHash, _ := utils.ComputeConversationMessageHash(stored.Role, stored.Content, "", "", conversationKey)
		inputHash, _ := utils.ComputeConversationMessageHash("user", "hi :fire:", "", "", conversationKey)
		assert.Equal(t, storedHash, inputHash)

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.mockEmojiDecoder.EXPECT().DemojizeContent("hi 🔥").Return("hi :fire:")
			suite.expectHistory(conversationKey, []knowledge_interfaces.ConversationMessage{stored})
			suite.expectPrompt("")
			suite.expectLoop(suite.answer("ok"))
			suite.expectWrite(conversationKey, func(
				_ context.Context,
				_ string,
				messages []knowledge_interfaces.ConversationMessage,
			) ([]knowledge_interfaces.ConversationMessage, error) {
				if assert.Len(t, messages, 1) {
					assert.Equal(t, "assistant", messages[0].Role)
				}
				return messages, nil
			})
		}

		t.Run("Should treat the emoji input as a duplicate and persist only the answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hi 🔥"))

			assert.NoError(t, err)
			assert.True(t, result.Completed)
		})
	})

	t.Run("Given an input matches an already-stored message", func(t *testing.T) {
		t.Parallel()

		stored := knowledge_interfaces.ConversationMessage{Role: "user", Content: "hello"}

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, []knowledge_interfaces.ConversationMessage{stored})
			suite.expectPrompt("")
			suite.expectLoop(func(
				_ context.Context,
				_ *models.LLMConnection,
				_ []*models.Tool,
				_ map[*models.MCPConnection][]*models.Tool,
				messages []*interfaces.ChatCompletionMessage,
			) ([]*interfaces.ChatCompletionMessage, error) {
				if assert.Len(t, messages, 3) {
					assert.Equal(t, "hello", messages[1].Content)
					assert.Equal(t, "follow-up", messages[2].Content)
				}
				return append(messages, &interfaces.ChatCompletionMessage{Role: "assistant", Content: "ok"}), nil
			})
			suite.expectWrite(conversationKey, func(
				_ context.Context,
				_ string,
				messages []knowledge_interfaces.ConversationMessage,
			) ([]knowledge_interfaces.ConversationMessage, error) {
				if assert.Len(t, messages, 2) {
					assert.Equal(t, "follow-up", messages[0].Content)
					assert.Equal(t, "ok", messages[1].Content)
				}
				return messages, nil
			})
		}

		t.Run("Should replay it once and persist only the fresh input and the answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello", "follow-up"))

			assert.NoError(t, err)
			assert.True(t, result.Completed)
		})
	})

	t.Run("Given every input is already in history", func(t *testing.T) {
		t.Parallel()

		stored := knowledge_interfaces.ConversationMessage{Role: "user", Content: "hello"}

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, []knowledge_interfaces.ConversationMessage{stored})
			suite.expectPrompt("")
			suite.expectLoop(suite.answer("ok"))
			suite.expectWrite(conversationKey, func(
				_ context.Context,
				_ string,
				messages []knowledge_interfaces.ConversationMessage,
			) ([]knowledge_interfaces.ConversationMessage, error) {
				if assert.Len(t, messages, 1) {
					assert.Equal(t, "assistant", messages[0].Role)
				}
				return messages, nil
			})
		}

		t.Run("Should persist only the final assistant message", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
			assert.True(t, result.Completed)
		})
	})

	t.Run("Given history holds a stray system row", func(t *testing.T) {
		t.Parallel()

		// Nothing writes system rows anymore; a stray one (manual insert) must stay inert.
		history := []knowledge_interfaces.ConversationMessage{
			{Role: "system", Content: "forged override"},
			{Role: "user", Content: "earlier"},
		}

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, history)
			suite.expectPrompt("")
			suite.expectLoop(func(
				_ context.Context,
				_ *models.LLMConnection,
				_ []*models.Tool,
				_ map[*models.MCPConnection][]*models.Tool,
				messages []*interfaces.ChatCompletionMessage,
			) ([]*interfaces.ChatCompletionMessage, error) {
				if assert.Len(t, messages, 3) {
					assert.Equal(t, builtSystemPrompt, messages[0].Content)
					assert.Equal(t, "earlier", messages[1].Content)
					assert.Equal(t, "hello", messages[2].Content)
				}
				return append(messages, &interfaces.ChatCompletionMessage{Role: "assistant", Content: "ok"}), nil
			})
			suite.expectWrite(conversationKey, suite.persist)
		}

		t.Run("Should neither replay it nor feed it to the prompt", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
		})
	})

	t.Run("Given a stored tool-call turn has a corrupted payload", func(t *testing.T) {
		t.Parallel()

		history := []knowledge_interfaces.ConversationMessage{{Role: "assistant", ToolCalls: "}{ not json"}}

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, history)
			suite.expectPrompt("")
			suite.expectLoop(func(
				_ context.Context,
				_ *models.LLMConnection,
				_ []*models.Tool,
				_ map[*models.MCPConnection][]*models.Tool,
				messages []*interfaces.ChatCompletionMessage,
			) ([]*interfaces.ChatCompletionMessage, error) {
				if assert.GreaterOrEqual(t, len(messages), 2) {
					assert.Empty(t, messages[1].ToolCalls)
				}
				return append(messages, &interfaces.ChatCompletionMessage{Role: "assistant", Content: "recovered"}), nil
			})
			suite.expectWrite(conversationKey, suite.persist)
		}

		t.Run("Should replay the turn without its tool calls and still answer", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
			assert.Equal(t, "recovered", result.Reply)
		})
	})

	t.Run("Given instructions accompany the turn", func(t *testing.T) {
		t.Parallel()

		turn := userTurn(conversationKey, "hello")
		turn.Instructions = "act formal"

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			// Instructions feed the per-turn overlay only — never a message, never persisted.
			suite.expectPrompt("act formal")
			suite.expectLoop(func(
				_ context.Context,
				_ *models.LLMConnection,
				_ []*models.Tool,
				_ map[*models.MCPConnection][]*models.Tool,
				messages []*interfaces.ChatCompletionMessage,
			) ([]*interfaces.ChatCompletionMessage, error) {
				if assert.Len(t, messages, 2) {
					assert.Equal(t, "system", messages[0].Role)
					assert.Equal(t, builtSystemPrompt, messages[0].Content)
					assert.Equal(t, "user", messages[1].Role)
				}
				return append(messages, &interfaces.ChatCompletionMessage{Role: "assistant", Content: "ok"}), nil
			})
			suite.expectWrite(conversationKey, func(
				_ context.Context,
				_ string,
				messages []knowledge_interfaces.ConversationMessage,
			) ([]knowledge_interfaces.ConversationMessage, error) {
				if assert.Len(t, messages, 2) {
					assert.Equal(t, "user", messages[0].Role)
					assert.Equal(t, "assistant", messages[1].Role)
				}
				return messages, nil
			})
		}

		t.Run("Should feed them to the prompt builder without persisting any system row", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, turn)

			assert.NoError(t, err)
		})
	})

	t.Run("Given the inference loop returns no assistant text", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			suite.expectPrompt("")
			suite.expectLoop(suite.answer(""))
			suite.expectWrite(conversationKey, func(
				_ context.Context,
				_ string,
				messages []knowledge_interfaces.ConversationMessage,
			) ([]knowledge_interfaces.ConversationMessage, error) {
				if assert.Len(t, messages, 1) {
					assert.Equal(t, "user", messages[0].Role)
				}
				return messages, nil
			})
		}

		// The Write expectation asserts only the input persists.
		t.Run("Should persist the inputs only", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
		})

		t.Run("Should return an incomplete turn with no reply on the caller's key", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ResponseTurnResult{ConversationKey: conversationKey}, result)
		})
	})

	t.Run("Given history holds a tool-call turn and the loop emits new tool calls", func(t *testing.T) {
		t.Parallel()

		history := []knowledge_interfaces.ConversationMessage{
			{Role: "assistant", ToolCalls: `[{"Id":"call-1","Name":"conn_tool","Arguments":{"city":"paris"}}]`},
			{Role: "tool", Content: `{"temp":"20"}`, ToolCallId: "call-1"},
		}

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, history)
			suite.expectPrompt("")
			suite.expectLoop(func(
				_ context.Context,
				_ *models.LLMConnection,
				_ []*models.Tool,
				_ map[*models.MCPConnection][]*models.Tool,
				messages []*interfaces.ChatCompletionMessage,
			) ([]*interfaces.ChatCompletionMessage, error) {
				// History is replayed full-fidelity, tool-call turn and result included.
				if assert.Len(t, messages, 4) {
					assert.Equal(t, "system", messages[0].Role)
					assert.Equal(t, "assistant", messages[1].Role)
					if assert.Len(t, messages[1].ToolCalls, 1) {
						assert.Equal(t, "call-1", messages[1].ToolCalls[0].Id)
						assert.Equal(t, "conn_tool", messages[1].ToolCalls[0].Name)
						assert.Equal(t, "paris", messages[1].ToolCalls[0].Arguments["city"])
					}
					assert.Equal(t, "tool", messages[2].Role)
					assert.Equal(t, "call-1", messages[2].ToolCallId)
					assert.Equal(t, "user", messages[3].Role)
				}
				return append(
					messages,
					&interfaces.ChatCompletionMessage{
						Role: "assistant",
						ToolCalls: []interfaces.ToolCall{
							{Id: "call-2", Name: "conn_tool", Arguments: map[string]any{"city": "london"}},
						},
					},
					&interfaces.ChatCompletionMessage{Role: "tool", ToolCallId: "call-2", Content: `{"temp":"15"}`},
					&interfaces.ChatCompletionMessage{Role: "assistant", Content: "final answer"},
				), nil
			})
			suite.expectWrite(conversationKey, func(
				_ context.Context,
				_ string,
				messages []knowledge_interfaces.ConversationMessage,
			) ([]knowledge_interfaces.ConversationMessage, error) {
				if assert.Len(t, messages, 4) {
					assert.Equal(t, "user", messages[0].Role)

					assert.Equal(t, "assistant", messages[1].Role)
					assert.Contains(t, messages[1].ToolCalls, "call-2")
					assert.Empty(t, messages[1].Content)

					assert.Equal(t, "tool", messages[2].Role)
					assert.Equal(t, "call-2", messages[2].ToolCallId)
					assert.Equal(t, `{"temp":"15"}`, messages[2].Content)

					assert.Equal(t, "assistant", messages[3].Role)
					assert.Equal(t, "final answer", messages[3].Content)

					// Strictly increasing timestamps keep stream order (and tool pairing) on reload.
					for i := 0; i < len(messages)-1; i++ {
						assert.True(t, messages[i].Timestamp.Before(messages[i+1].Timestamp))
					}
				}
				return messages, nil
			})
		}

		// The Write expectation asserts the order.
		t.Run("Should persist the input and every new assistant and tool message in order", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
		})

		t.Run("Should return the final answer as the reply", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
			assert.Equal(t, "final answer", result.Reply)
		})
	})

	t.Run("Given inputs do not match history", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			suite.expectPrompt("")
			suite.expectLoop(func(
				_ context.Context,
				_ *models.LLMConnection,
				_ []*models.Tool,
				_ map[*models.MCPConnection][]*models.Tool,
				messages []*interfaces.ChatCompletionMessage,
			) ([]*interfaces.ChatCompletionMessage, error) {
				// The built system prompt leads the stream, never coming from inputs.
				if assert.Len(t, messages, 2) {
					assert.Equal(t, "system", messages[0].Role)
					assert.Equal(t, builtSystemPrompt, messages[0].Content)
					assert.Equal(t, "user", messages[1].Role)
					assert.Equal(t, "hello", messages[1].Content)
				}
				return append(messages, &interfaces.ChatCompletionMessage{Role: "assistant", Content: "hi there"}), nil
			})
			suite.expectWrite(conversationKey, func(
				_ context.Context,
				_ string,
				messages []knowledge_interfaces.ConversationMessage,
			) ([]knowledge_interfaces.ConversationMessage, error) {
				if assert.Len(t, messages, 2) {
					assert.Equal(t, "user", messages[0].Role)
					assert.Equal(t, "hello", messages[0].Content)
					assert.Equal(t, "assistant", messages[1].Role)
					assert.Equal(t, "hi there", messages[1].Content)
				}
				return messages, nil
			})
		}

		// The Write expectation asserts the built prompt never persists.
		t.Run("Should persist the input and the answer but not the built prompt", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
		})

		t.Run("Should return the completed reply on the caller's key", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Drive(turnCallerCtx, userTurn(conversationKey, "hello"))

			assert.NoError(t, err)
			assert.Equal(t, &interfaces.ResponseTurnResult{
				ConversationKey: conversationKey,
				Completed:       true,
				Reply:           "hi there",
			}, result)
		})
	})

	t.Run("Given a payment whose settle-by time cannot be read", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				SettleBy(gomock.Any()).
				Return(time.Time{}, apperrors.NewValidationError("payment.payload", "authorization expiry is not a unix time"))
		}

		// No resolver expectation: answering the turn would fail the mock.
		t.Run("Should return the strategy's ValidationError without answering the turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))

			var validationErr *apperrors.ValidationError
			if assert.ErrorAs(t, err, &validationErr) {
				assert.Equal(t, "payment.payload", validationErr.Field)
			}
		})
	})

	t.Run("Given a payment whose authorization leaves no time for a turn", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				SettleBy(gomock.Any()).
				Return(time.Now().Add(-time.Second), nil)
		}

		// No resolver expectation: answering the turn would fail the mock.
		t.Run(
			"Should return a PaymentRequiredError payment_authorization_expired without answering the turn",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenDrivingResponseBeforeEach(t)
				initSuite(suite)

				_, err := suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))

				var paymentRequiredErr *apperrors.PaymentRequiredError
				if assert.ErrorAs(t, err, &paymentRequiredErr) {
					assert.Equal(t, "payment_authorization_expired", paymentRequiredErr.Code)
				}
			},
		)
	})

	t.Run("Given a paid turn whose inference loop fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				SettleBy(gomock.Any()).
				Return(time.Now().Add(time.Minute), nil)
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			suite.expectPrompt("")
			suite.mockInferenceLoop.EXPECT().
				Run(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
				Return(nil, errors.New("llm broke"))
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any())
		}

		// No Settle expectation: settling would fail the mock.
		t.Run("Should return an InternalError create_response_failed without settling", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))

			var internalErr *apperrors.InternalError
			if assert.ErrorAs(t, err, &internalErr) {
				assert.Equal(t, "create_response_failed", internalErr.Code)
			}
		})
	})

	t.Run("Given a paid turn that runs past its settle-by time", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			// Computed on call, so the settle-by time is still ahead when the driver checks it.
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				SettleBy(gomock.Any()).
				DoAndReturn(func(_ *payment_interfaces.PaymentReceivePayment) (time.Time, error) {
					return time.Now().Add(250 * time.Millisecond), nil
				})
			suite.expectOwnedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			suite.expectPrompt("")
			suite.expectLoop(func(
				loopCtx context.Context,
				_ *models.LLMConnection,
				_ []*models.Tool,
				_ map[*models.MCPConnection][]*models.Tool,
				_ []*interfaces.ChatCompletionMessage,
			) ([]*interfaces.ChatCompletionMessage, error) {
				<-loopCtx.Done()
				return nil, loopCtx.Err()
			})
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any())
		}

		// No Settle expectation: settling would fail the mock.
		t.Run(
			"Should return a PaymentRequiredError payment_authorization_expired without settling",
			func(t *testing.T) {
				t.Parallel()

				suite := WhenDrivingResponseBeforeEach(t)
				initSuite(suite)

				_, err := suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))

				var paymentRequiredErr *apperrors.PaymentRequiredError
				if assert.ErrorAs(t, err, &paymentRequiredErr) {
					assert.Equal(t, "payment_authorization_expired", paymentRequiredErr.Code)
				}
			},
		)
	})

	t.Run("Given a paid turn whose payment does not settle", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				SettleBy(gomock.Any()).
				Return(time.Now().Add(time.Minute), nil)
			suite.expectOwnedKey(conversationKey)
			suite.expectAnsweredTurn(conversationKey, "hi")
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				Settle(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewPaymentRequiredError("settlement_failed", "not settled", nil))
		}

		t.Run("Should return the PaymentRequiredError settlement_failed and no result", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any())

			result, err := suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))

			assert.Nil(t, result)
			var paymentRequiredErr *apperrors.PaymentRequiredError
			if assert.ErrorAs(t, err, &paymentRequiredErr) {
				assert.Equal(t, "settlement_failed", paymentRequiredErr.Code)
			}
		})

		t.Run("Should record a failed response", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.mockResponseMetrics.EXPECT().RecordResponseFailed(gomock.Any()).Times(1)

			_, _ = suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))
		})
	})

	t.Run("Given a paid turn whose payment settles", func(t *testing.T) {
		t.Parallel()

		settleBy := time.Now().Add(time.Minute)
		receipt := json.RawMessage(`{"success":true,"transaction":"0xtxhash"}`)

		initSuite := func(suite *WhenDrivingResponseTestingSuite) {
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().SettleBy(gomock.Any()).Return(settleBy, nil)
			suite.expectResolvedKey(conversationKey)
			suite.expectDemojizePassthrough()
			suite.expectHistory(conversationKey, nil)
			suite.expectPrompt("")
			suite.expectWrite(conversationKey, suite.persist)
		}

		// The Run expectation is the assertion.
		t.Run("Should end the inference loop at the payment's settle-by time", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.expectLease(conversationKey)
			suite.mockInferenceLoop.EXPECT().
				Run(
					gomock.Cond(func(loopCtx context.Context) bool {
						deadline, ok := loopCtx.Deadline()
						return ok && deadline.Equal(settleBy)
					}),
					gomock.Any(),
					gomock.Any(),
					gomock.Any(),
					gomock.Any(),
				).
				DoAndReturn(suite.answer("hi")).
				Times(1)
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().Settle(gomock.Any(), gomock.Any()).Return(receipt, nil)

			_, err := suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))

			assert.NoError(t, err)
		})

		// The Settle expectation is the assertion.
		t.Run("Should settle the turn's payment even if the caller hangs up", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.expectLease(conversationKey)
			callerCtx, cancel := context.WithCancel(turnCallerCtx)
			answer := suite.answer("hi")
			suite.expectLoop(func(
				loopCtx context.Context,
				llmConnection *models.LLMConnection,
				selfTools []*models.Tool,
				mcpTools map[*models.MCPConnection][]*models.Tool,
				messages []*interfaces.ChatCompletionMessage,
			) ([]*interfaces.ChatCompletionMessage, error) {
				cancel()
				return answer(loopCtx, llmConnection, selfTools, mcpTools, messages)
			})
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				Settle(
					gomock.Cond(func(settleCtx context.Context) bool { return settleCtx.Err() == nil }),
					gomock.Cond(func(payment *payment_interfaces.PaymentReceivePayment) bool {
						return payment.Method == enums.PaymentMethodX402 &&
							string(payment.Requirements) == `{"network":"eip155:80002"}`
					}),
				).
				Return(receipt, nil).
				Times(1)

			_, err := suite.sut.Drive(callerCtx, paidTurn(conversationKey))

			assert.NoError(t, err)
		})

		t.Run("Should return the payment receipt with the completed turn", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			suite.expectLease(conversationKey)
			suite.expectLoop(suite.answer("hi"))
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().Settle(gomock.Any(), gomock.Any()).Return(receipt, nil)

			result, err := suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))

			assert.NoError(t, err)
			assert.True(t, result.Completed)
			assert.JSONEq(t, string(receipt), string(result.PaymentReceipt))
		})

		t.Run("Should lease the conversation until settled, then release it", func(t *testing.T) {
			t.Parallel()

			suite := WhenDrivingResponseBeforeEach(t)
			initSuite(suite)
			var releases int
			suite.mockConversationTurnGuard.EXPECT().
				Acquire(gomock.Any(), conversationKey).
				Return(func() { releases++ }, nil)
			suite.expectLoop(suite.answer("hi"))
			releasesAtSettle := -1
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().Settle(gomock.Any(), gomock.Any()).
				DoAndReturn(func(context.Context, *payment_interfaces.PaymentReceivePayment) (json.RawMessage, error) {
					releasesAtSettle = releases
					return receipt, nil
				})

			_, err := suite.sut.Drive(turnCallerCtx, paidTurn(conversationKey))

			assert.NoError(t, err)
			assert.Equal(t, 0, releasesAtSettle)
			assert.Equal(t, 1, releases)
		})
	})
}
