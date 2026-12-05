package use_cases

import (
	"context"
	goerrors "errors"
	"time"

	knowledge_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_knowledge/services/interfaces"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	metrics_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/metrics/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	traces_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_reasoning/traces/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/google/uuid"
)

type CreateResponseInterface interface {
	// Execute runs the turn in the caller's session and echoes the key it sent, never the scoped storage id.
	// A paid turn ends by its payment's settle-by time and answers only once the payment settled.
	Execute(ctx context.Context, request *requests.CreateResponseRequest) (*responses.CreateResponseResponse, error)
}

type CreateResponse struct {
	responseDriver                     interfaces.ResponseDriverInterface
	conversationResolver               knowledge_interfaces.ConversationResolverInterface
	paymentReceiveSettlementStrategies payment_interfaces.PaymentReceiveSettlementStrategiesInterface
	responseMetrics                    metrics_interfaces.ResponseMetricsInterface
	reasoningTracer                    traces_interfaces.ReasoningTracerInterface
}

func NewCreateResponse(
	responseDriver interfaces.ResponseDriverInterface,
	conversationResolver knowledge_interfaces.ConversationResolverInterface,
	paymentReceiveSettlementStrategies payment_interfaces.PaymentReceiveSettlementStrategiesInterface,
	responseMetrics metrics_interfaces.ResponseMetricsInterface,
	reasoningTracer traces_interfaces.ReasoningTracerInterface,
) *CreateResponse {
	return &CreateResponse{
		responseDriver:                     responseDriver,
		conversationResolver:               conversationResolver,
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

func (u *CreateResponse) Execute(
	ctx context.Context,
	request *requests.CreateResponseRequest,
) (*responses.CreateResponseResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	callerId, err := helpers.RequireCallerId(ctx)
	if err != nil {
		return nil, err
	}

	paid, err := u.preparePaidTurn(request)
	if err != nil {
		return nil, err
	}

	conversationId, err := u.conversationResolver.Resolve(ctx, request.ConversationKey(), callerId)
	if err != nil {
		u.responseMetrics.RecordResponseFailed(ctx)
		return nil, u.resolveError(err)
	}
	echoedId := request.ConversationKey()
	if echoedId == "" {
		echoedId = conversationId
	}

	ctx, span := u.reasoningTracer.StartInference(ctx, conversationId, request.Model)
	defer span.End()

	inputs := make([]knowledge_interfaces.ConversationMessage, 0, len(request.Input))
	for _, message := range request.Input {
		inputs = append(inputs, knowledge_interfaces.ConversationMessage{
			Role:      message.Role,
			Content:   message.Content,
			Timestamp: time.Now(),
		})
	}

	turnCtx, cancel := u.turnContext(ctx, paid)
	defer cancel()
	persisted, err := u.responseDriver.Drive(turnCtx, conversationId, request.Instructions, inputs)
	if err != nil {
		span.Fail(err)
		u.responseMetrics.RecordResponseFailed(ctx)
		if paid != nil && goerrors.Is(turnCtx.Err(), context.DeadlineExceeded) {
			return nil, errors.NewPaymentRequiredError(
				"payment_authorization_expired",
				"the turn ran past what its payment authorization allows",
				err,
			)
		}
		return nil, errors.NewInternalError("create_response_failed", err)
	}

	response := u.buildResponse(request, echoedId, persisted)
	if paid != nil {
		// The work is done: a caller hanging up must not skip collecting its payment.
		receipt, err := paid.paymentReceiveSettlementStrategy.Settle(context.WithoutCancel(ctx), paid.payment)
		if err != nil {
			span.Fail(err)
			u.responseMetrics.RecordResponseFailed(ctx)
			return nil, err
		}
		response.PaymentReceipt = receipt
	}

	u.responseMetrics.RecordResponseSucceeded(ctx)
	return response, nil
}

// preparePaidTurn refuses a payment whose authorization leaves no time for a turn; nil for a free turn.
func (u *CreateResponse) preparePaidTurn(request *requests.CreateResponseRequest) (*paidTurn, error) {
	if request.Payment == nil {
		return nil, nil
	}
	payment := request.Payment.ToPayment()
	paymentReceiveSettlementStrategy, ok := u.paymentReceiveSettlementStrategies.For(payment.Method)
	if !ok {
		return nil, errors.NewInternalError(
			"create_response_failed",
			goerrors.New("no settlement strategy for payment method "+payment.Method.String()),
		)
	}
	settleBy, err := paymentReceiveSettlementStrategy.SettleBy(payment)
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
		payment:                          payment,
		paymentReceiveSettlementStrategy: paymentReceiveSettlementStrategy,
		settleBy:                         settleBy,
	}, nil
}

// turnContext ends a paid turn at its settle-by time, so the payment can still settle.
func (u *CreateResponse) turnContext(ctx context.Context, paid *paidTurn) (context.Context, context.CancelFunc) {
	if paid == nil {
		return context.WithCancel(ctx)
	}
	return context.WithDeadline(ctx, paid.settleBy)
}

// resolveError maps caller-caused outcomes to 409; anything else is a 500.
func (u *CreateResponse) resolveError(err error) error {
	switch {
	case goerrors.Is(err, errors.ErrConversationUnavailable):
		return errors.NewConflictError("conversation_unavailable", err.Error())
	case goerrors.Is(err, errors.ErrAgentNotMinted):
		return errors.NewConflictError("agent_not_minted", err.Error())
	default:
		return errors.NewInternalError("create_response_failed", err)
	}
}

func (u *CreateResponse) buildResponse(
	request *requests.CreateResponseRequest,
	conversationId string,
	persisted *knowledge_interfaces.ConversationMessage,
) *responses.CreateResponseResponse {
	response := &responses.CreateResponseResponse{
		Id:           conversationId,
		Object:       "response",
		CreatedAt:    time.Now().Unix(),
		Status:       "incomplete",
		Model:        request.Model,
		Output:       []responses.OutputItem{},
		Conversation: &responses.ConversationRef{Id: conversationId},
		Metadata:     request.Metadata,
	}
	if previous := request.PreviousResponseId; previous != "" {
		response.PreviousResponseId = &previous
	}

	if persisted != nil {
		response.Status = "completed"
		response.Output = []responses.OutputItem{
			{
				Type:   "message",
				Id:     "msg_" + uuid.NewString(),
				Status: "completed",
				Role:   "assistant",
				Content: []responses.OutputContent{
					{
						Type:        "output_text",
						Text:        persisted.Content,
						Annotations: []any{},
					},
				},
			},
		}
	}

	return response
}
