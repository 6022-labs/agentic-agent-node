package use_cases_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	payment_repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/repositories_mocks"
	payment_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenAuthorizingPaymentReceiveAccessTestingSuite struct {
	sut *use_cases.AuthorizePaymentReceiveAccess

	mockEvaluator                     *payment_interfaces_mocks.MockX402PaymentReceivePolicyEvaluatorInterface
	mockPaymentReceiveNonceRepository *payment_repositories_mocks.MockPaymentReceiveNonceRepositoryInterface
}

func WhenAuthorizingPaymentReceiveAccessBeforeEach(
	t *testing.T,
) *WhenAuthorizingPaymentReceiveAccessTestingSuite {
	mockController := gomock.NewController(t)

	mockEvaluator := payment_interfaces_mocks.NewMockX402PaymentReceivePolicyEvaluatorInterface(mockController)
	mockPaymentReceiveNonceRepository := payment_repositories_mocks.NewMockPaymentReceiveNonceRepositoryInterface(
		mockController,
	)

	return &WhenAuthorizingPaymentReceiveAccessTestingSuite{
		sut: use_cases.NewAuthorizePaymentReceiveAccess(
			mockEvaluator,
			mockPaymentReceiveNonceRepository,
		),
		mockEvaluator:                     mockEvaluator,
		mockPaymentReceiveNonceRepository: mockPaymentReceiveNonceRepository,
	}
}

func TestWhenAuthorizingPaymentReceiveAccess(t *testing.T) {
	t.Parallel()

	t.Run("Given the address is not an address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without evaluating", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{
				Address: "not-an-address",
			})

			assert.Nil(t, response)
			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
			assert.Equal(t, "address", validationError.Field)
		})
	})

	t.Run("Given the evaluator fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			suite.mockEvaluator.EXPECT().
				Evaluate(gomock.Any(), gomock.Any()).
				Return(nil, apperrors.NewInternalError("access_evaluation_failed", nil)).
				Times(1)
		}

		t.Run("Should propagate the error rather than refuse", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.Nil(t, response)
			var internalError *apperrors.InternalError
			assert.ErrorAs(t, err, &internalError)
		})
	})

	t.Run("Given the evaluator refuses", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			suite.mockEvaluator.EXPECT().
				Evaluate(gomock.Any(), gomock.Any()).
				Return(&payment_interfaces.PaymentReceiveAccessDecision{
					Outcome:   enums.PaymentReceiveAccessOutcomePaymentRequired,
					ErrorCode: "invalid_exact_evm_payload_authorization_value_mismatch",
				}, nil).
				Times(1)
		}

		t.Run("Should carry no settlement", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, response.Outcome)
			assert.Equal(t, "invalid_exact_evm_payload_authorization_value_mismatch", response.ErrorCode)
			assert.Nil(t, response.Settlement)
		})
	})

	t.Run("Given the evaluator authorizes a payable request", func(t *testing.T) {
		t.Parallel()

		payer := common_tests.RandomEthAddress().Hex()

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			// The credentials the evaluator receives are the use case's only real work.
			suite.mockEvaluator.EXPECT().
				Evaluate(gomock.Any(), &payment_interfaces.PaymentReceiveAccessCredentials{
					Address:          payer,
					PaymentSignature: "a-header",
				}).
				Return(&payment_interfaces.PaymentReceiveAccessDecision{
					Outcome: enums.PaymentReceiveAccessOutcomePayable,
					Payer:   payer,
					Accepts: []x402.PaymentRequirements{{Network: "eip155:80002", Amount: "10000"}},
					Settlement: &payment_interfaces.PaymentReceiveSettlement{
						Requirements:       x402.PaymentRequirements{Amount: "10000"},
						FacilitatorBaseUrl: "https://facilitator.test",
						Network:            "eip155:80002",
					},
				}, nil).
				Times(1)
		}

		t.Run("Should map the settlement the gateway needs", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{
				Address:          "  " + payer + "  ",
				PaymentSignature: "  a-header  ",
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePayable, response.Outcome)
			assert.NotNil(t, response.Settlement)
			assert.Equal(t, "https://facilitator.test", response.Settlement.FacilitatorBaseUrl)
			assert.Equal(t, "eip155:80002", response.Settlement.Network)
			// Payer becomes the caller's identity downstream, so it must survive the mapping.
			assert.Equal(t, payer, response.Payer)
			assert.Len(t, response.Accepts, 1)
		})
	})

	t.Run("Given a signature granted access and purging expired nonces fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			suite.mockEvaluator.EXPECT().
				Evaluate(gomock.Any(), gomock.Any()).
				Return(signedFreeDecision(common_tests.RandomEthAddress().Hex()), nil).
				Times(1)
			suite.mockPaymentReceiveNonceRepository.EXPECT().
				DeleteExpired(gomock.Any(), gomock.Any()).
				Return(assert.AnError).
				Times(1)
		}

		t.Run("Should return an InternalError rather than grant access", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.Nil(t, response)
			var internalError *apperrors.InternalError
			assert.ErrorAs(t, err, &internalError)
			assert.Equal(t, "access_evaluation_failed", internalError.Code)
		})
	})

	t.Run("Given a signature granted access and claiming its nonce fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			suite.mockEvaluator.EXPECT().
				Evaluate(gomock.Any(), gomock.Any()).
				Return(signedFreeDecision(common_tests.RandomEthAddress().Hex()), nil).
				Times(1)
			suite.mockPaymentReceiveNonceRepository.EXPECT().DeleteExpired(gomock.Any(), gomock.Any()).Return(nil)
			suite.mockPaymentReceiveNonceRepository.EXPECT().
				Claim(gomock.Any(), gomock.Any()).
				Return(false, assert.AnError).
				Times(1)
		}

		t.Run("Should return an InternalError rather than grant access", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.Nil(t, response)
			var internalError *apperrors.InternalError
			assert.ErrorAs(t, err, &internalError)
			assert.Equal(t, "access_evaluation_failed", internalError.Code)
		})
	})

	t.Run("Given a signature whose nonce was already used", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			suite.mockEvaluator.EXPECT().
				Evaluate(gomock.Any(), gomock.Any()).
				Return(signedFreeDecision(common_tests.RandomEthAddress().Hex()), nil).
				Times(1)
			suite.mockPaymentReceiveNonceRepository.EXPECT().DeleteExpired(gomock.Any(), gomock.Any()).Return(nil)
			suite.mockPaymentReceiveNonceRepository.EXPECT().Claim(gomock.Any(), gomock.Any()).Return(false, nil)
		}

		t.Run("Should require payment as a replay", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, response.Outcome)
			assert.Equal(t, "payment_signature_already_used", response.ErrorCode)
			assert.Empty(t, response.Payer)
			assert.Empty(t, response.Nonce)
			assert.Len(t, response.Accepts, 1)
		})
	})

	t.Run("Given a caller a single-use proof proved", func(t *testing.T) {
		t.Parallel()

		payer := common_tests.RandomEthAddress().Hex()
		expiresAt := time.Now().Add(time.Minute).Truncate(time.Second)

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			suite.mockEvaluator.EXPECT().
				Evaluate(gomock.Any(), &payment_interfaces.PaymentReceiveAccessCredentials{
					Address: payer,
					AddressProof: &payment_interfaces.PaymentReceiveAddressProof{
						Nonce:     "proof:0123456789abcdef0123456789abcdef",
						ExpiresAt: expiresAt,
					},
				}).
				Return(&payment_interfaces.PaymentReceiveAccessDecision{
					Outcome: enums.PaymentReceiveAccessOutcomePaymentRequired,
				}, nil).
				Times(1)
		}

		// The Evaluate expectation in initSuite is the assertion.
		t.Run("Should hand the address proof to the evaluator", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{
				Address: payer,
				AddressProof: &requests.PaymentReceiveAddressProofRequest{
					Nonce:     "proof:0123456789abcdef0123456789abcdef",
					ExpiresAt: &expiresAt,
				},
			})

			assert.NoError(t, err)
		})
	})

	t.Run("Given a signature whose nonce is new", func(t *testing.T) {
		t.Parallel()

		payer := common_tests.RandomEthAddress().Hex()
		decision := signedFreeDecision(payer)

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			suite.mockEvaluator.EXPECT().Evaluate(gomock.Any(), gomock.Any()).Return(decision, nil)
			gomock.InOrder(
				// The verifier still accepts a signature in its last second, so its row must outlive it.
				suite.mockPaymentReceiveNonceRepository.EXPECT().
					DeleteExpired(gomock.Any(), gomock.Cond(func(cutoff time.Time) bool {
						return !cutoff.After(time.Now().Add(-time.Minute))
					})).
					Return(nil).
					Times(1),
				suite.mockPaymentReceiveNonceRepository.EXPECT().
					Claim(gomock.Any(), &models.PaymentReceiveNonce{
						Payer:     strings.ToLower(payer),
						Nonce:     decision.Nonce.Value,
						ExpiresAt: decision.Nonce.ExpiresAt,
					}).
					Return(true, nil).
					Times(1),
			)
		}

		// The InOrder expectations in initSuite are the assertion.
		t.Run("Should purge long-expired nonces before claiming it", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			_, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.NoError(t, err)
		})

		t.Run("Should hand the claimed nonce to the gateway", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomeFree, response.Outcome)
			assert.Equal(t, payer, response.Payer)
			assert.Equal(t, decision.Nonce.Value, response.Nonce)
		})
	})
}

// signedFreeDecision is free access a signature earned, so it carries a nonce to spend.
func signedFreeDecision(payer string) *payment_interfaces.PaymentReceiveAccessDecision {
	return &payment_interfaces.PaymentReceiveAccessDecision{
		Outcome: enums.PaymentReceiveAccessOutcomeFree,
		Payer:   payer,
		Accepts: []x402.PaymentRequirements{{Network: "eip155:80002", Amount: "0"}},
		Nonce: &payment_interfaces.PaymentReceiveSignedNonce{
			Value:     "171",
			ExpiresAt: time.Now().Add(time.Minute).Truncate(time.Second),
		},
	}
}
