package use_cases_test

import (
	"context"
	"encoding/json"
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
	"go.uber.org/zap"
)

type WhenAuthorizingPaymentReceiveAccessTestingSuite struct {
	sut *use_cases.AuthorizePaymentReceiveAccess

	mockEvaluator                          *payment_interfaces_mocks.MockX402PaymentReceivePolicyEvaluatorInterface
	mockPaymentReceiveSettlementStrategies *payment_interfaces_mocks.MockPaymentReceiveSettlementStrategiesInterface
	mockPaymentReceiveSettlementStrategy   *payment_interfaces_mocks.MockPaymentReceiveSettlementStrategyInterface
	mockPaymentReceiveNonceRepository      *payment_repositories_mocks.MockPaymentReceiveNonceRepositoryInterface
}

func WhenAuthorizingPaymentReceiveAccessBeforeEach(
	t *testing.T,
) *WhenAuthorizingPaymentReceiveAccessTestingSuite {
	mockController := gomock.NewController(t)

	mockEvaluator := payment_interfaces_mocks.NewMockX402PaymentReceivePolicyEvaluatorInterface(mockController)
	mockPaymentReceiveSettlementStrategies := payment_interfaces_mocks.NewMockPaymentReceiveSettlementStrategiesInterface(
		mockController,
	)
	mockPaymentReceiveSettlementStrategy := payment_interfaces_mocks.NewMockPaymentReceiveSettlementStrategyInterface(
		mockController,
	)
	mockPaymentReceiveSettlementStrategies.EXPECT().
		For(enums.PaymentMethodX402).
		Return(mockPaymentReceiveSettlementStrategy, true).
		AnyTimes()
	mockPaymentReceiveNonceRepository := payment_repositories_mocks.NewMockPaymentReceiveNonceRepositoryInterface(
		mockController,
	)

	return &WhenAuthorizingPaymentReceiveAccessTestingSuite{
		sut: use_cases.NewAuthorizePaymentReceiveAccess(
			zap.NewNop(),
			mockEvaluator,
			mockPaymentReceiveSettlementStrategies,
			mockPaymentReceiveNonceRepository,
		),
		mockEvaluator:                          mockEvaluator,
		mockPaymentReceiveSettlementStrategies: mockPaymentReceiveSettlementStrategies,
		mockPaymentReceiveSettlementStrategy:   mockPaymentReceiveSettlementStrategy,
		mockPaymentReceiveNonceRepository:      mockPaymentReceiveNonceRepository,
	}
}

func (s *WhenAuthorizingPaymentReceiveAccessTestingSuite) expectClaim() {
	s.mockPaymentReceiveNonceRepository.EXPECT().DeleteExpired(gomock.Any(), gomock.Any()).Return(nil)
	s.mockPaymentReceiveNonceRepository.EXPECT().Claim(gomock.Any(), gomock.Any()).Return(true, nil)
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

		t.Run("Should carry no payment", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, response.Outcome)
			assert.Equal(t, "invalid_exact_evm_payload_authorization_value_mismatch", response.ErrorCode)
			assert.Nil(t, response.Payment)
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

	t.Run("Given a payable signature the facilitator refuses", func(t *testing.T) {
		t.Parallel()

		payer := common_tests.RandomEthAddress().Hex()
		decision := payableDecision(payer)

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			suite.mockEvaluator.EXPECT().Evaluate(gomock.Any(), gomock.Any()).Return(decision, nil)
			suite.expectClaim()
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				Verify(gomock.Any(), decision.Payment).
				Return(apperrors.NewPaymentRequiredError("insufficient_funds", "refused", nil))
		}

		t.Run("Should require payment with the facilitator's reason", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)
			suite.mockPaymentReceiveNonceRepository.EXPECT().
				DeleteByPayerAndNonce(gomock.Any(), gomock.Any(), gomock.Any())

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, response.Outcome)
			assert.Equal(t, "insufficient_funds", response.ErrorCode)
			assert.Nil(t, response.Payment)
			assert.Empty(t, response.Nonce)
		})

		// The DeleteByPayerAndNonce expectation is the assertion.
		t.Run("Should release the claimed nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)
			suite.mockPaymentReceiveNonceRepository.EXPECT().
				DeleteByPayerAndNonce(gomock.Any(), strings.ToLower(payer), decision.Nonce.Value).
				Return(nil).
				Times(1)

			_, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.NoError(t, err)
		})
	})

	t.Run("Given a payable signature and the facilitator is unreachable", func(t *testing.T) {
		t.Parallel()

		payer := common_tests.RandomEthAddress().Hex()
		decision := payableDecision(payer)

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			suite.mockEvaluator.EXPECT().Evaluate(gomock.Any(), gomock.Any()).Return(decision, nil)
			suite.expectClaim()
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				Verify(gomock.Any(), decision.Payment).
				Return(apperrors.NewUnavailableError(apperrors.FacilitatorUnavailableCode, "down", assert.AnError))
		}

		t.Run("Should return an UnavailableError facilitator_unavailable", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)
			suite.mockPaymentReceiveNonceRepository.EXPECT().
				DeleteByPayerAndNonce(gomock.Any(), gomock.Any(), gomock.Any())

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})

			assert.Nil(t, response)
			var unavailableError *apperrors.UnavailableError
			assert.ErrorAs(t, err, &unavailableError)
			assert.Equal(t, apperrors.FacilitatorUnavailableCode, unavailableError.Code)
		})

		// The DeleteByPayerAndNonce expectation is the assertion.
		t.Run("Should release the claimed nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)
			suite.mockPaymentReceiveNonceRepository.EXPECT().
				DeleteByPayerAndNonce(gomock.Any(), strings.ToLower(payer), decision.Nonce.Value).
				Return(nil).
				Times(1)

			_, _ = suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{})
		})
	})

	t.Run("Given a payable signature the facilitator verifies", func(t *testing.T) {
		t.Parallel()

		payer := common_tests.RandomEthAddress().Hex()
		decision := payableDecision(payer)

		initSuite := func(suite *WhenAuthorizingPaymentReceiveAccessTestingSuite) {
			// The credentials the evaluator receives are sanitized by the use case.
			suite.mockEvaluator.EXPECT().
				Evaluate(gomock.Any(), &payment_interfaces.PaymentReceiveAccessCredentials{
					Address:          payer,
					PaymentSignature: "a-header",
				}).
				Return(decision, nil).
				Times(1)
			suite.expectClaim()
		}

		// The Verify expectation is the assertion.
		t.Run("Should verify the payment once its nonce is claimed", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().
				Verify(gomock.Any(), decision.Payment).
				Return(nil).
				Times(1)

			_, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{
				Address:          "  " + payer + "  ",
				PaymentSignature: "  a-header  ",
			})

			assert.NoError(t, err)
		})

		t.Run("Should hand the verified payment to the gateway", func(t *testing.T) {
			t.Parallel()

			suite := WhenAuthorizingPaymentReceiveAccessBeforeEach(t)
			initSuite(suite)
			suite.mockPaymentReceiveSettlementStrategy.EXPECT().Verify(gomock.Any(), gomock.Any()).Return(nil)

			response, err := suite.sut.Execute(context.Background(), &requests.AuthorizePaymentReceiveAccessRequest{
				Address:          payer,
				PaymentSignature: "a-header",
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePayable, response.Outcome)
			if assert.NotNil(t, response.Payment) {
				assert.Equal(t, enums.PaymentMethodX402, response.Payment.Method)
				assert.JSONEq(t, string(decision.Payment.Payload), string(response.Payment.Payload))
				assert.JSONEq(t, string(decision.Payment.Requirements), string(response.Payment.Requirements))
			}
			// Payer becomes the caller's identity downstream, so it must survive the mapping.
			assert.Equal(t, payer, response.Payer)
			assert.Equal(t, decision.Nonce.Value, response.Nonce)
		})
	})
}

func payableDecision(payer string) *payment_interfaces.PaymentReceiveAccessDecision {
	return &payment_interfaces.PaymentReceiveAccessDecision{
		Outcome: enums.PaymentReceiveAccessOutcomePayable,
		Payer:   payer,
		Accepts: []x402.PaymentRequirements{{Network: "eip155:80002", Amount: "10000"}},
		Payment: &payment_interfaces.PaymentReceivePayment{
			Method:       enums.PaymentMethodX402,
			Payload:      json.RawMessage(`{"x402Version":2}`),
			Requirements: json.RawMessage(`{"network":"eip155:80002","amount":"10000"}`),
		},
		Nonce: &payment_interfaces.PaymentReceiveSignedNonce{
			Value:     "172",
			ExpiresAt: time.Now().Add(time.Minute).Truncate(time.Second),
		},
	}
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
