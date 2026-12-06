package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"

	job_models "github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job_reasoning/services"
	payment_enums "github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	use_cases_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_reasoning_mocks/use_cases_mocks"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
)

const a2aTaskJobInput = `{"inputs":[{"role":"user","content":"hello"}],` +
	`"payment":{"method":"x402","payload":{"x402Version":2},"requirements":{"network":"eip155:8453"}}}`

type WhenHandlingA2ATaskJobTestingSuite struct {
	sut *services.A2ATaskJobHandler

	mockHandleA2ATask *use_cases_mocks.MockHandleA2ATaskInterface
}

func WhenHandlingA2ATaskJobBeforeEach(t *testing.T) *WhenHandlingA2ATaskJobTestingSuite {
	mockController := gomock.NewController(t)
	mockHandleA2ATask := use_cases_mocks.NewMockHandleA2ATaskInterface(mockController)

	return &WhenHandlingA2ATaskJobTestingSuite{
		sut:               services.NewA2ATaskJobHandler(zap.NewNop(), mockHandleA2ATask),
		mockHandleA2ATask: mockHandleA2ATask,
	}
}

func newA2ATaskJob() *job_models.Job {
	return &job_models.Job{
		Id:             "job-1",
		Input:          a2aTaskJobInput,
		OwnerId:        lo.ToPtr("caller-1"),
		ConversationId: lo.ToPtr("ctx-1"),
	}
}

func TestWhenHandlingA2ATaskJob(t *testing.T) {
	t.Parallel()

	t.Run("Given a job whose input is not JSON", func(t *testing.T) {
		t.Parallel()

		job := newA2ATaskJob()
		job.Input = "{not-json"

		t.Run("Should not drive the task", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2ATaskJobBeforeEach(t)
			suite.mockHandleA2ATask.EXPECT().Execute(gomock.Any(), gomock.Any()).Times(0)

			_, _ = suite.sut.Handle(context.Background(), job)
		})

		t.Run("Should return the internal error message", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2ATaskJobBeforeEach(t)

			result, err := suite.sut.Handle(context.Background(), job)

			assert.Empty(t, result)
			assert.EqualError(t, err, apperrors.InternalErrorMessage)
		})
	})

	t.Run("Given a job with a caller", func(t *testing.T) {
		t.Parallel()

		t.Run("Should drive that job", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2ATaskJobBeforeEach(t)
			job := newA2ATaskJob()
			suite.mockHandleA2ATask.EXPECT().
				Execute(gomock.Any(), gomock.Cond(func(request *requests.HandleA2ATaskRequest) bool {
					return request.OwnerId == "caller-1" && request.ConversationId == "ctx-1"
				})).
				Return(&responses.HandleA2ATaskResponse{Completed: true, Reply: "answer"}, nil).
				Times(1)

			_, err := suite.sut.Handle(context.Background(), job)

			assert.NoError(t, err)
		})
	})

	failures := []struct {
		given    string
		err      error
		expected string
	}{
		{
			"a validation error",
			apperrors.NewValidationError("contextId", "cannot be empty"),
			"validation error on field 'contextId': cannot be empty",
		},
		{
			"a bad request error",
			apperrors.NewBadRequestError("invalid_input", "the input is invalid"),
			"the input is invalid",
		},
		{"a conflict error", apperrors.NewConflictError("context_busy", "the context is busy"), "the context is busy"},
		{
			"a not found error",
			apperrors.NewNotFoundError("llm_config_not_found", "no LLM is configured"),
			"no LLM is configured",
		},
		{
			"an unavailable error carrying a cause",
			apperrors.NewUnavailableError(
				"settlement_failed",
				"the payment could not be settled",
				errors.New("dial https://rpc.internal/key-123"),
			),
			"the payment could not be settled",
		},
		{
			"a payment required error carrying a cause",
			apperrors.NewPaymentRequiredError(
				apperrors.SettlementFailedCode,
				"the payment could not be settled",
				errors.New("dial https://facilitator.internal/key-123"),
			),
			"the payment could not be settled",
		},
		{
			"an internal error",
			apperrors.NewInternalError("db_failed", errors.New("dial postgres://db.internal")),
			apperrors.InternalErrorMessage,
		},
		{
			"an internal error wrapping a not found error",
			apperrors.NewInternalError("db_failed", apperrors.NewNotFoundError("row", "row not found")),
			apperrors.InternalErrorMessage,
		},
		{"a plain error", errors.New("dial https://llm.internal/key-123"), apperrors.InternalErrorMessage},
	}
	for _, failure := range failures {
		t.Run("Given the task fails with "+failure.given, func(t *testing.T) {
			t.Parallel()

			t.Run("Should return only its caller message, never a cause", func(t *testing.T) {
				t.Parallel()

				suite := WhenHandlingA2ATaskJobBeforeEach(t)
				suite.mockHandleA2ATask.EXPECT().Execute(gomock.Any(), gomock.Any()).Return(nil, failure.err)

				_, err := suite.sut.Handle(context.Background(), newA2ATaskJob())

				assert.EqualError(t, err, failure.expected)
			})
		})
	}

	t.Run("Given the task completes", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenHandlingA2ATaskJobTestingSuite) {
			suite.mockHandleA2ATask.EXPECT().
				Execute(gomock.Any(), gomock.Any()).
				Return(&responses.HandleA2ATaskResponse{
					Completed:      true,
					Reply:          "answer",
					PaymentReceipt: json.RawMessage(`{"success":true,"transaction":"0xtxhash"}`),
				}, nil)
		}

		t.Run("Should drive the job as an A2A task with its owner, conversation and input", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2ATaskJobBeforeEach(t)
			job := newA2ATaskJob()
			suite.mockHandleA2ATask.EXPECT().
				Execute(gomock.Any(), &requests.HandleA2ATaskRequest{
					OwnerId:        "caller-1",
					ConversationId: "ctx-1",
					Inputs:         []requests.HandleA2ATaskInputRequest{{Role: "user", Content: "hello"}},
					Payment: &requests.TurnPaymentRequest{
						Method:       payment_enums.PaymentMethodX402,
						Payload:      json.RawMessage(`{"x402Version":2}`),
						Requirements: json.RawMessage(`{"network":"eip155:8453"}`),
					},
				}).
				Return(&responses.HandleA2ATaskResponse{Completed: true, Reply: "answer"}, nil).
				Times(1)

			_, err := suite.sut.Handle(context.Background(), job)

			assert.NoError(t, err)
		})

		t.Run("Should return the result as JSON", func(t *testing.T) {
			t.Parallel()

			suite := WhenHandlingA2ATaskJobBeforeEach(t)
			initSuite(suite)

			result, err := suite.sut.Handle(context.Background(), newA2ATaskJob())

			assert.NoError(t, err)
			assert.JSONEq(
				t,
				`{"completed":true,"reply":"answer","paymentReceipt":{"success":true,"transaction":"0xtxhash"}}`,
				result,
			)
		})
	})
}
