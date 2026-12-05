package services_test

import (
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/services"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	identity_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_identity_mocks/services_mocks/interfaces_mocks"
	payment_repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/repositories_mocks"
	payment_interfaces_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/services_mocks/interfaces_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenEvaluatingX402AccessTestingSuite struct {
	sut *services.X402PaymentReceivePolicyEvaluator

	mockPaymentReceivePolicyProvider           *payment_interfaces_mocks.MockPaymentReceivePolicyProviderInterface
	mockPaymentReceiveRuleRepository           *payment_repositories_mocks.MockPaymentReceiveRuleRepositoryInterface
	mockPaymentReceiveRuleX402ConfigRepository *payment_repositories_mocks.MockPaymentReceiveRuleX402ConfigRepositoryInterface
	mockPaymentReceiveRulePriceRepository      *payment_repositories_mocks.MockPaymentReceiveRulePriceRepositoryInterface
	mockAgentCollectionMembershipVerifier      *identity_interfaces_mocks.MockAgentCollectionMembershipVerifierInterface
	callerKey                                  *ecdsa.PrivateKey
}

func WhenEvaluatingX402AccessBeforeEach(t *testing.T) *WhenEvaluatingX402AccessTestingSuite {
	mockController := gomock.NewController(t)

	callerKey, err := crypto.GenerateKey()
	assert.NoError(t, err)

	mockPaymentReceivePolicyProvider := payment_interfaces_mocks.NewMockPaymentReceivePolicyProviderInterface(
		mockController,
	)
	mockPaymentReceiveRuleRepository := payment_repositories_mocks.NewMockPaymentReceiveRuleRepositoryInterface(
		mockController,
	)
	mockPaymentReceiveRuleX402ConfigRepository :=
		payment_repositories_mocks.NewMockPaymentReceiveRuleX402ConfigRepositoryInterface(mockController)
	mockPaymentReceiveRulePriceRepository := payment_repositories_mocks.NewMockPaymentReceiveRulePriceRepositoryInterface(
		mockController,
	)

	mockAgentCollectionMembershipVerifier :=
		identity_interfaces_mocks.NewMockAgentCollectionMembershipVerifierInterface(mockController)

	// The node can settle on the rules' network; an unsettleable rule overrides this per Given.
	facilitators := &runtime_common_settings.PaymentReceiveSettings{
		Facilitators: runtime_common_settings.PaymentFacilitatorsSettings{
			"eip155:80002": runtime_common_settings.PaymentFacilitator{
				Network:           "eip155:80002",
				BaseUrl:           "https://facilitator.test",
				MaxTimeoutSeconds: 90,
			}},
	}

	return &WhenEvaluatingX402AccessTestingSuite{
		sut: services.NewX402PaymentReceivePolicyEvaluator(
			mockPaymentReceivePolicyProvider,
			mockPaymentReceiveRuleRepository,
			mockPaymentReceiveRuleX402ConfigRepository,
			mockPaymentReceiveRulePriceRepository,
			services.NewX402PaymentVerifier(),
			mockAgentCollectionMembershipVerifier,
			facilitators,
		),

		mockPaymentReceivePolicyProvider:           mockPaymentReceivePolicyProvider,
		mockPaymentReceiveRuleRepository:           mockPaymentReceiveRuleRepository,
		mockPaymentReceiveRuleX402ConfigRepository: mockPaymentReceiveRuleX402ConfigRepository,
		mockPaymentReceiveRulePriceRepository:      mockPaymentReceiveRulePriceRepository,
		mockAgentCollectionMembershipVerifier:      mockAgentCollectionMembershipVerifier,
		callerKey:                                  callerKey,
	}
}

// x402TestRule is one token's rule with its config and prices.
type x402TestRule struct {
	config *models.PaymentReceiveRuleX402Config
	prices []models.PaymentReceiveRulePrice
}

// expectRules stubs the policy and one x402 rule per entry.
func (s *WhenEvaluatingX402AccessTestingSuite) expectRules(entries ...x402TestRule) {
	agent := model_builders.NewAgentBuilder().Build()
	policy := model_builders.NewPaymentReceivePolicyBuilder().WithAgentId(agent.Id).Build()

	s.mockPaymentReceivePolicyProvider.EXPECT().Ensure(gomock.Any()).Return(policy, agent, nil).Times(1)

	rules := make([]models.PaymentReceiveRule, 0, len(entries))
	for i := range entries {
		rule := model_builders.NewPaymentReceiveRuleBuilder().WithPolicyId(policy.Id).Build()
		rule.Method = enums.PaymentMethodX402
		rules = append(rules, *rule)

		config := entries[i].config
		config.PaymentReceiveRuleId = rule.Id
		s.mockPaymentReceiveRuleX402ConfigRepository.EXPECT().GetByRuleId(gomock.Any(), rule.Id).Return(config, nil)
		s.mockPaymentReceiveRulePriceRepository.EXPECT().
			ListByRuleId(gomock.Any(), rule.Id).
			Return(entries[i].prices, nil)
	}
	s.mockPaymentReceiveRuleRepository.EXPECT().ListByPolicyId(gomock.Any(), policy.Id).Return(rules, nil).Times(1)
}

// signedHeader signs the quote the way an x402 client would and encodes the header.
func (s *WhenEvaluatingX402AccessTestingSuite) signedHeader(
	t *testing.T,
	config *models.PaymentReceiveRuleX402Config,
) string {
	t.Helper()

	from := crypto.PubkeyToAddress(s.callerKey.PublicKey)
	payload := signX402Payment(t, s.callerKey, x402TestAuthorization(from.Hex(), config), config)
	header, err := x402.EncodeBase64Json(payload)
	assert.NoError(t, err)
	return header
}

func publicRule(price string) x402TestRule {
	return scopedRule(price, ".*")
}

func scopedRule(price string, patterns ...string) x402TestRule {
	return x402TestRule{
		config: x402TestAcceptOption(),
		prices: []models.PaymentReceiveRulePrice{{Price: price, AddressPatterns: patterns}},
	}
}

func collectionRule(price string, collection models.PaymentReceiveRulePriceCollection) x402TestRule {
	return x402TestRule{
		config: x402TestAcceptOption(),
		prices: []models.PaymentReceiveRulePrice{{
			Price:           price,
			AddressPatterns: []string{},
			Collections:     []models.PaymentReceiveRulePriceCollection{collection},
		}},
	}
}

func randomCollection() models.PaymentReceiveRulePriceCollection {
	return models.PaymentReceiveRulePriceCollection{
		Network: "eip155:80002",
		Address: strings.ToLower(common_tests.RandomEthAddress().Hex()),
	}
}

func TestWhenEvaluatingX402Access(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("Given the agent is not minted yet", func(t *testing.T) {
		t.Parallel()

		// Pre-mint there is no policy to materialize, so the route simply has nothing to sell.
		t.Run("Should require payment with nothing to advertise", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			suite.mockPaymentReceivePolicyProvider.EXPECT().
				Ensure(gomock.Any()).
				Return(nil, nil, apperrors.NewConflictError("agent_not_minted", "")).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, decision.Outcome)
			assert.Empty(t, decision.Accepts)
		})
	})

	t.Run("Given listing the rules fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError rather than a refusal", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			agent := model_builders.NewAgentBuilder().Build()
			policy := model_builders.NewPaymentReceivePolicyBuilder().WithAgentId(agent.Id).Build()
			suite.mockPaymentReceivePolicyProvider.EXPECT().Ensure(gomock.Any()).Return(policy, agent, nil).Times(1)
			suite.mockPaymentReceiveRuleRepository.EXPECT().
				ListByPolicyId(gomock.Any(), policy.Id).
				Return(nil, assert.AnError).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{})

			assert.Nil(t, decision)
			var internalError *apperrors.InternalError
			assert.ErrorAs(t, err, &internalError)
		})
	})

	t.Run("Given a rule whose x402 config cannot be read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError rather than a refusal", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			agent := model_builders.NewAgentBuilder().Build()
			policy := model_builders.NewPaymentReceivePolicyBuilder().WithAgentId(agent.Id).Build()
			rule := model_builders.NewPaymentReceiveRuleBuilder().WithPolicyId(policy.Id).Build()
			rule.Method = enums.PaymentMethodX402
			suite.mockPaymentReceivePolicyProvider.EXPECT().Ensure(gomock.Any()).Return(policy, agent, nil)
			suite.mockPaymentReceiveRuleRepository.EXPECT().
				ListByPolicyId(gomock.Any(), policy.Id).
				Return([]models.PaymentReceiveRule{*rule}, nil)
			suite.mockPaymentReceiveRuleX402ConfigRepository.EXPECT().
				GetByRuleId(gomock.Any(), rule.Id).
				Return(nil, assert.AnError)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{})

			assert.Nil(t, decision)
			var internalError *apperrors.InternalError
			assert.ErrorAs(t, err, &internalError)
			assert.Equal(t, "access_evaluation_failed", internalError.Code)
		})
	})

	t.Run("Given listing a rule's prices fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an InternalError rather than a refusal", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			agent := model_builders.NewAgentBuilder().Build()
			policy := model_builders.NewPaymentReceivePolicyBuilder().WithAgentId(agent.Id).Build()
			rule := model_builders.NewPaymentReceiveRuleBuilder().WithPolicyId(policy.Id).Build()
			rule.Method = enums.PaymentMethodX402
			suite.mockPaymentReceivePolicyProvider.EXPECT().Ensure(gomock.Any()).Return(policy, agent, nil)
			suite.mockPaymentReceiveRuleRepository.EXPECT().
				ListByPolicyId(gomock.Any(), policy.Id).
				Return([]models.PaymentReceiveRule{*rule}, nil)
			suite.mockPaymentReceiveRuleX402ConfigRepository.EXPECT().
				GetByRuleId(gomock.Any(), rule.Id).
				Return(x402TestAcceptOption(), nil)
			suite.mockPaymentReceiveRulePriceRepository.EXPECT().
				ListByRuleId(gomock.Any(), rule.Id).
				Return(nil, assert.AnError)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{})

			assert.Nil(t, decision)
			var internalError *apperrors.InternalError
			assert.ErrorAs(t, err, &internalError)
			assert.Equal(t, "access_evaluation_failed", internalError.Code)
		})
	})

	t.Run("Given a JWT-proven caller a free rule covers", func(t *testing.T) {
		t.Parallel()

		t.Run("Should grant free access without a signature", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			suite.expectRules(scopedRule("0", strings.ToLower(caller.Hex())))

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				Address: caller.Hex(),
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomeFree, decision.Outcome)
			assert.Equal(t, caller.Hex(), decision.Payer)
		})

		// No signature means nothing a replay could reuse.
		t.Run("Should carry no nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			suite.expectRules(scopedRule("0", strings.ToLower(caller.Hex())))

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				Address: caller.Hex(),
			})

			assert.NoError(t, err)
			assert.Nil(t, decision.Nonce)
		})
	})

	t.Run("Given a JWT-proven caller no free rule covers", func(t *testing.T) {
		t.Parallel()

		t.Run("Should require payment", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			suite.expectRules(scopedRule("0", strings.ToLower(common_tests.RandomEthAddress().Hex())))

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				Address: crypto.PubkeyToAddress(suite.callerKey.PublicKey).Hex(),
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, decision.Outcome)
		})
	})

	t.Run("Given a caller proven by a single-use proof a free rule covers", func(t *testing.T) {
		t.Parallel()

		expiresAt := time.Now().Add(5 * time.Minute).Truncate(time.Second)

		// A proof can be replayed until it expires, so the free access it buys is claimed once.
		t.Run("Should carry the proof's nonce as given and its expiry", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			suite.expectRules(scopedRule("0", strings.ToLower(caller.Hex())))

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				Address: caller.Hex(),
				AddressProof: &payment_interfaces.PaymentReceiveAddressProof{
					Nonce:     "proof:0123456789abcdef0123456789abcdef",
					ExpiresAt: expiresAt,
				},
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomeFree, decision.Outcome)
			assert.Equal(t, &payment_interfaces.PaymentReceiveSignedNonce{
				Value:     "proof:0123456789abcdef0123456789abcdef",
				ExpiresAt: expiresAt,
			}, decision.Nonce)
		})
	})

	t.Run("Given a caller proven by a single-use proof no free rule covers", func(t *testing.T) {
		t.Parallel()

		t.Run("Should require payment without a nonce", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			suite.expectRules(scopedRule("0", strings.ToLower(common_tests.RandomEthAddress().Hex())))

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				Address: crypto.PubkeyToAddress(suite.callerKey.PublicKey).Hex(),
				AddressProof: &payment_interfaces.PaymentReceiveAddressProof{
					Nonce:     "proof:0123456789abcdef0123456789abcdef",
					ExpiresAt: time.Now().Add(5 * time.Minute),
				},
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, decision.Outcome)
			assert.Nil(t, decision.Nonce)
		})
	})

	t.Run("Given a JWT-proven caller a free price's collection covers", func(t *testing.T) {
		t.Parallel()

		t.Run("Should grant free access without a signature", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			collection := randomCollection()
			suite.expectRules(collectionRule("0", collection))
			suite.mockAgentCollectionMembershipVerifier.EXPECT().
				IsMember("80002", common.HexToAddress(collection.Address), caller).
				Return(true, nil).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				Address: caller.Hex(),
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomeFree, decision.Outcome)
			assert.Equal(t, caller.Hex(), decision.Payer)
		})
	})

	t.Run("Given a JWT-proven caller outside a free price's collection", func(t *testing.T) {
		t.Parallel()

		t.Run("Should require payment", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			collection := randomCollection()
			suite.expectRules(collectionRule("0", collection))
			suite.mockAgentCollectionMembershipVerifier.EXPECT().
				IsMember("80002", common.HexToAddress(collection.Address), caller).
				Return(false, nil).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				Address: caller.Hex(),
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, decision.Outcome)
		})
	})

	t.Run("Given a JWT-proven caller a free price's patterns already cover", func(t *testing.T) {
		t.Parallel()

		// No IsMember expectation: reading the collection would fail the case.
		t.Run("Should grant free access without reading the collection", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			rule := collectionRule("0", randomCollection())
			rule.prices[0].AddressPatterns = []string{strings.ToLower(caller.Hex())}
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				Address: caller.Hex(),
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomeFree, decision.Outcome)
		})
	})

	t.Run("Given reading a collection's membership fails", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an UnavailableError rather than a refusal", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			collection := randomCollection()
			suite.expectRules(collectionRule("0", collection))
			suite.mockAgentCollectionMembershipVerifier.EXPECT().
				IsMember("80002", common.HexToAddress(collection.Address), caller).
				Return(false, assert.AnError).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				Address: caller.Hex(),
			})

			assert.Nil(t, decision)
			var unavailableError *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableError) {
				assert.Equal(t, "collection_membership_unavailable", unavailableError.Code)
			}
		})
	})

	t.Run("Given no credentials at all", func(t *testing.T) {
		t.Parallel()

		t.Run("Should advertise only the public rules", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			scoped := scopedRule("10000", strings.ToLower(common_tests.RandomEthAddress().Hex()))
			// Distinct payTo so the advertised entry identifies which rule was chosen.
			scoped.config.PayTo = common_tests.RandomEthAddress().Hex()
			suite.expectRules(publicRule("10000"), scoped)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, decision.Outcome)
			// The scoped rule stays hidden: advertising it would leak its address patterns.
			if assert.Len(t, decision.Accepts, 1) {
				assert.Equal(t, x402TestAcceptOption().PayTo, decision.Accepts[0].PayTo)
				assert.Equal(t, 90, decision.Accepts[0].MaxTimeoutSeconds)
				// eip3009 needs the token's domain to sign; permit2 rules carry none.
				assert.Equal(t, "eip3009", decision.Accepts[0].Extra["assetTransferMethod"])
			}
		})
	})

	t.Run("Given a rule with a public price and a private one", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEvaluatingX402AccessTestingSuite) {
			rule := publicRule("10000")
			// Stored lowercased as the one-rule-per-token key.
			rule.config.Asset = strings.ToLower(rule.config.Asset)
			rule.prices = append(rule.prices, models.PaymentReceiveRulePrice{
				Price:           "0",
				AddressPatterns: []string{strings.ToLower(common_tests.RandomEthAddress().Hex())},
			})
			suite.expectRules(rule)
		}

		t.Run("Should advertise only the public price", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			initSuite(suite)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{})

			assert.NoError(t, err)
			if assert.Len(t, decision.Accepts, 1) {
				assert.Equal(t, "10000", decision.Accepts[0].Amount)
			}
		})

		t.Run("Should advertise the token address checksummed", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			initSuite(suite)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{})

			assert.NoError(t, err)
			if assert.Len(t, decision.Accepts, 1) {
				assert.Equal(t, x402TestAcceptOption().Asset, decision.Accepts[0].Asset)
			}
		})
	})

	t.Run("Given a paid rule on a network with no facilitator", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not advertise it, since it could never settle", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			unsettleable := publicRule("10000")
			unsettleable.config.Network = "eip155:1"
			suite.expectRules(unsettleable)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{})

			assert.NoError(t, err)
			assert.Empty(t, decision.Accepts)
		})
	})

	t.Run("Given a free public rule on a network with no facilitator", func(t *testing.T) {
		t.Parallel()

		// Callers sign within maxTimeoutSeconds, and the evaluator refuses a signature that outlives it.
		t.Run("Should advertise the default maxTimeoutSeconds", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			free := publicRule("0")
			free.config.Network = "eip155:1"
			suite.expectRules(free)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{})

			assert.NoError(t, err)
			if assert.Len(t, decision.Accepts, 1) {
				assert.Equal(t, 60, decision.Accepts[0].MaxTimeoutSeconds)
			}
		})
	})

	t.Run("Given a malformed payment signature", func(t *testing.T) {
		t.Parallel()

		t.Run("Should say so in the refusal", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			suite.expectRules(publicRule("10000"))

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: "not-base64-json",
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, decision.Outcome)
			assert.Equal(t, "malformed_payment_signature", decision.ErrorCode)
		})
	})

	t.Run("Given a signature paying a payTo no rule uses", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse as unmatched", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			signedAgainst := x402TestAcceptOption()
			signedAgainst.PayTo = common_tests.RandomEthAddress().Hex()
			header := suite.signedHeader(t, signedAgainst)

			suite.expectRules(publicRule("10000"))

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, "no_matching_payment_requirements", decision.ErrorCode)
		})
	})

	t.Run("Given an authorization outside its validity window", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse as expired", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule("10000")
			from := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			authorization := x402TestAuthorization(from.Hex(), rule.config)
			authorization.ValidBefore = fmt.Sprintf("%d", time.Now().Unix()-30)
			header, encodeErr := x402.EncodeBase64Json(signX402Payment(t, suite.callerKey, authorization, rule.config))
			assert.NoError(t, encodeErr)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, "authorization_expired", decision.ErrorCode)
		})
	})

	t.Run("Given a signature that does not recover to the authorization's payer", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse as an invalid signature", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule("10000")
			payload := signX402Payment(t, suite.callerKey, x402TestAuthorization(
				common_tests.RandomEthAddress().Hex(), rule.config,
			), rule.config)
			header, encodeErr := x402.EncodeBase64Json(payload)
			assert.NoError(t, encodeErr)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, "invalid_payment_signature", decision.ErrorCode)
		})
	})

	t.Run("Given a payload carrying a second, unsigned authorization", func(t *testing.T) {
		t.Parallel()

		// A payload signs exactly one authorization. Attaching an unsigned permit2 blob beside a
		// genuine eip3009 one used to hijack the amount check, since the method-neutral reader
		// takes permit2 first while the eip3009 verifier never looks at it.
		initSuite := func(suite *WhenEvaluatingX402AccessTestingSuite) string {
			rule := publicRule(testPrice)
			config := rule.config

			from := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			auth := x402TestAuthorization(from.Hex(), config)
			auth.Value = "1" // genuinely signed, but worth almost nothing
			payload := signX402Payment(t, suite.callerKey, auth, config)
			payload.Payload.Permit2Authorization = &x402.Permit2Authorization{
				Permitted: x402.Permit2TokenPermissions{Token: config.Asset, Amount: "999999999999"},
				From:      from.Hex(),
				Spender:   x402.Permit2Spender,
				Nonce:     "1",
				Deadline:  "99999999999",
				Witness:   x402.Permit2Witness{To: config.PayTo, ValidAfter: "0"},
			}
			raw, err := json.Marshal(payload)
			assert.NoError(t, err)
			header, err := x402.EncodeBase64Json(json.RawMessage(raw))
			assert.NoError(t, err)

			suite.expectRules(rule)
			return header
		}

		t.Run("Should not authorize a rule the signed amount does not cover", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			header := initSuite(suite)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.NotEqual(t, enums.PaymentReceiveAccessOutcomePayable, decision.Outcome,
				"paying 1 atomic unit must not authorize a rule priced at %s", testPrice)
		})
	})

	t.Run("Given an authorization valid for longer than the allowed window", func(t *testing.T) {
		t.Parallel()

		// Its nonce row would outlive the purge for as long as the signer chose.
		t.Run("Should refuse it as too long-lived", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule("10000")
			from := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			authorization := x402TestAuthorization(from.Hex(), rule.config)
			authorization.ValidBefore = fmt.Sprintf("%d", time.Now().Add(2*time.Hour).Unix())
			header, encodeErr := x402.EncodeBase64Json(signX402Payment(t, suite.callerKey, authorization, rule.config))
			assert.NoError(t, encodeErr)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, decision.Outcome)
			assert.Equal(t, "authorization_validity_too_long", decision.ErrorCode)
			assert.Nil(t, decision.Nonce)
		})
	})

	t.Run("Given a signer no rule entitles", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse as unmatched", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			scoped := scopedRule("10000", strings.ToLower(common_tests.RandomEthAddress().Hex()))
			header := suite.signedHeader(t, scoped.config)
			suite.expectRules(scoped)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, "no_matching_payment_requirements", decision.ErrorCode)
		})
	})

	t.Run("Given the signed amount is below the rule's price", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an exact value mismatch", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule("999999999")
			// The signature is worth testPrice; the rule now asks for more.
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, "invalid_exact_evm_payload_authorization_value_mismatch", decision.ErrorCode)
		})
	})

	t.Run("Given the signed amount is above the rule's price", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse the overpayment as an exact value mismatch", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule("1")
			// The signature is worth testPrice; exact settles only the price itself.
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePaymentRequired, decision.Outcome)
			assert.Equal(t, "invalid_exact_evm_payload_authorization_value_mismatch", decision.ErrorCode)
			assert.Nil(t, decision.Payment)
		})
	})

	t.Run("Given accepted names another amount than the signed one", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it as an exact value mismatch", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule(testPrice)
			from := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			payload := signX402Payment(t, suite.callerKey, x402TestAuthorization(from.Hex(), rule.config), rule.config)
			payload.Accepted.Amount = "1"
			header, err := x402.EncodeBase64Json(payload)
			assert.NoError(t, err)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, "invalid_exact_evm_payload_authorization_value_mismatch", decision.ErrorCode)
		})
	})

	t.Run("Given accepted spells the price with a leading zero", func(t *testing.T) {
		t.Parallel()

		t.Run("Should refuse it, since the facilitator compares the amount as text", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule(testPrice)
			from := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			payload := signX402Payment(t, suite.callerKey, x402TestAuthorization(from.Hex(), rule.config), rule.config)
			payload.Accepted.Amount = "0" + testPrice
			header, err := x402.EncodeBase64Json(payload)
			assert.NoError(t, err)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, "invalid_exact_evm_payload_authorization_value_mismatch", decision.ErrorCode)
		})
	})

	t.Run("Given the payer is entitled to a private price below the public one", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenEvaluatingX402AccessTestingSuite) x402TestRule {
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			rule := publicRule(testPrice)
			rule.prices = append(rule.prices, models.PaymentReceiveRulePrice{
				Price:           "4000",
				AddressPatterns: []string{strings.ToLower(caller.Hex())},
			})
			suite.expectRules(rule)
			return rule
		}

		t.Run("Should settle the public price when the payer signs it", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := initSuite(suite)
			header := suite.signedHeader(t, rule.config)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			if assert.NotNil(t, decision.Payment) {
				assert.Equal(t, testPrice, paidRequirements(t, decision).Amount)
			}
		})

		t.Run("Should settle the private price when the payer signs it", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := initSuite(suite)
			from := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			authorization := x402TestAuthorization(from.Hex(), rule.config)
			authorization.Value = "4000"
			header, err := x402.EncodeBase64Json(signX402Payment(t, suite.callerKey, authorization, rule.config))
			assert.NoError(t, err)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			if assert.NotNil(t, decision.Payment) {
				assert.Equal(t, "4000", paidRequirements(t, decision).Amount)
			}
		})
	})

	t.Run("Given another token's rule has a free price for the payer", func(t *testing.T) {
		t.Parallel()

		// Only the token the payer signed for can entitle them; another token's free price must not leak in.
		t.Run("Should charge the signed token's price instead of granting free access", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			signed := publicRule(testPrice)
			// Same network and payee, so both rules are candidates until the signature is checked.
			other := scopedRule("0", strings.ToLower(caller.Hex()))
			other.config.Asset = common_tests.RandomEthAddress().Hex()
			header := suite.signedHeader(t, signed.config)
			suite.expectRules(signed, other)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePayable, decision.Outcome)
			if assert.NotNil(t, decision.Payment) {
				assert.Equal(t, testPrice, paidRequirements(t, decision).Amount)
				assert.Equal(t, x402TestAcceptOption().Asset, paidRequirements(t, decision).Asset)
			}
		})
	})

	t.Run("Given the payer is entitled to a free price as well", func(t *testing.T) {
		t.Parallel()

		// A free entitlement wins, so a payer covered by a free price is never charged.
		t.Run("Should grant free access rather than settle", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			rule := publicRule(testPrice)
			rule.prices = append(rule.prices, models.PaymentReceiveRulePrice{
				Price:           "0",
				AddressPatterns: []string{strings.ToLower(caller.Hex())},
			})
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomeFree, decision.Outcome)
			assert.Nil(t, decision.Payment)
		})

		// The orchestrator's identity call signs 0 while accepted still echoes the advertised price.
		t.Run("Should grant free access to a zero signature whose accepted names the paid price", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			rule := publicRule(testPrice)
			rule.prices = append(rule.prices, models.PaymentReceiveRulePrice{
				Price:           "0",
				AddressPatterns: []string{strings.ToLower(caller.Hex())},
			})
			authorization := x402TestAuthorization(caller.Hex(), rule.config)
			authorization.Value = "0"
			payload := signX402Payment(t, suite.callerKey, authorization, rule.config)
			payload.Accepted.Amount = testPrice
			header, err := x402.EncodeBase64Json(payload)
			assert.NoError(t, err)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomeFree, decision.Outcome)
			assert.Nil(t, decision.Payment)
		})

		t.Run("Should carry the signed nonce in decimal", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			rule := publicRule(testPrice)
			rule.prices = append(rule.prices, models.PaymentReceiveRulePrice{
				Price:           "0",
				AddressPatterns: []string{strings.ToLower(caller.Hex())},
			})
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			if assert.NotNil(t, decision.Nonce) {
				assert.Equal(t, x402TestNonceDecimal(t), decision.Nonce.Value)
				assert.WithinDuration(t, time.Now().Add(60*time.Second), decision.Nonce.ExpiresAt, 5*time.Second)
			}
		})
	})

	t.Run("Given a signed payer a free price's collection covers", func(t *testing.T) {
		t.Parallel()

		t.Run("Should grant free access rather than settle", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			collection := randomCollection()
			rule := publicRule(testPrice)
			rule.prices = append(rule.prices, collectionRule("0", collection).prices...)
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)
			suite.mockAgentCollectionMembershipVerifier.EXPECT().
				IsMember("80002", common.HexToAddress(collection.Address), caller).
				Return(true, nil).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomeFree, decision.Outcome)
			assert.Nil(t, decision.Payment)
		})

		t.Run("Should not advertise the collection's price", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			collection := randomCollection()
			rule := publicRule(testPrice)
			rule.prices = append(rule.prices, collectionRule("0", collection).prices...)
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)
			suite.mockAgentCollectionMembershipVerifier.EXPECT().
				IsMember("80002", common.HexToAddress(collection.Address), caller).
				Return(true, nil).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			if assert.Len(t, decision.Accepts, 1) {
				assert.Equal(t, testPrice, decision.Accepts[0].Amount)
			}
		})
	})

	t.Run("Given a signed payer of a public price whose free collection cannot be read", func(t *testing.T) {
		t.Parallel()

		t.Run("Should be payable", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			collection := randomCollection()
			rule := publicRule(testPrice)
			rule.prices = append(rule.prices, collectionRule("0", collection).prices...)
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)
			suite.mockAgentCollectionMembershipVerifier.EXPECT().
				IsMember("80002", common.HexToAddress(collection.Address), caller).
				Return(false, assert.AnError).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePayable, decision.Outcome)
		})
	})

	t.Run("Given a signed payer a paid collection price covers", func(t *testing.T) {
		t.Parallel()

		t.Run("Should be payable at that price", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			collection := randomCollection()
			rule := collectionRule(testPrice, collection)
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)
			suite.mockAgentCollectionMembershipVerifier.EXPECT().
				IsMember("80002", common.HexToAddress(collection.Address), caller).
				Return(true, nil).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePayable, decision.Outcome)
			if assert.NotNil(t, decision.Payment) {
				assert.Equal(t, testPrice, paidRequirements(t, decision).Amount)
			}
		})
	})

	t.Run("Given a signed payer and a paid collection price they did not sign", func(t *testing.T) {
		t.Parallel()

		// No IsMember expectation: an unsigned paid price is never read.
		t.Run("Should not read the collection", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule(testPrice)
			rule.prices = append(rule.prices, collectionRule("5", randomCollection()).prices...)
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePayable, decision.Outcome)
		})
	})

	t.Run("Given a signed payer only an unreadable collection could entitle", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return an UnavailableError rather than a refusal", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			caller := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			collection := randomCollection()
			rule := collectionRule(testPrice, collection)
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)
			suite.mockAgentCollectionMembershipVerifier.EXPECT().
				IsMember("80002", common.HexToAddress(collection.Address), caller).
				Return(false, assert.AnError).
				Times(1)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.Nil(t, decision)
			var unavailableError *apperrors.UnavailableError
			if assert.ErrorAs(t, err, &unavailableError) {
				assert.Equal(t, "collection_membership_unavailable", unavailableError.Code)
			}
		})
	})

	t.Run("Given a Permit2 signature that covers a public paid rule", func(t *testing.T) {
		t.Parallel()

		// Permit2 signs a decimal uint256, already the stored form.
		t.Run("Should carry its nonce unchanged", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := x402TestRule{
				config: x402Permit2TestConfig(),
				prices: []models.PaymentReceiveRulePrice{{Price: testPrice, AddressPatterns: []string{".*"}}},
			}
			from := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			header, encodeErr := x402.EncodeBase64Json(signPermit2Payment(
				t,
				suite.callerKey,
				x402Permit2TestAuthorization(from.Hex(), rule.config),
				rule.config,
			))
			assert.NoError(t, encodeErr)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePayable, decision.Outcome)
			if assert.NotNil(t, decision.Nonce) {
				assert.Equal(t, permit2TestNonce, decision.Nonce.Value)
			}
		})
	})

	t.Run("Given a payload accepting another network than the rule's", func(t *testing.T) {
		t.Parallel()

		t.Run("Should not be payable", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule(testPrice)
			from := crypto.PubkeyToAddress(suite.callerKey.PublicKey)
			payload := signX402Payment(t, suite.callerKey, x402TestAuthorization(from.Hex(), rule.config), rule.config)
			payload.Accepted.Network = "eip155:1"
			header, err := x402.EncodeBase64Json(payload)
			assert.NoError(t, err)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, "no_matching_payment_requirements", decision.ErrorCode)
		})
	})

	t.Run("Given a signature that covers a public paid rule", func(t *testing.T) {
		t.Parallel()

		t.Run("Should be payable and carry what settles it", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule(testPrice)
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			assert.Equal(t, enums.PaymentReceiveAccessOutcomePayable, decision.Outcome)
			assert.Equal(t, crypto.PubkeyToAddress(suite.callerKey.PublicKey).Hex(), decision.Payer)
			if assert.NotNil(t, decision.Payment) {
				assert.Equal(t, enums.PaymentMethodX402, decision.Payment.Method)
				assert.Equal(t, testPrice, paidRequirements(t, decision).Amount)
				var payload x402.PaymentPayload
				assert.NoError(t, json.Unmarshal(decision.Payment.Payload, &payload))
				assert.Equal(t, testPrice, payload.Payload.Eip3009Authorization.Value)
			}
		})

		t.Run("Should carry the signed nonce and when the signature expires", func(t *testing.T) {
			t.Parallel()

			suite := WhenEvaluatingX402AccessBeforeEach(t)
			rule := publicRule(testPrice)
			header := suite.signedHeader(t, rule.config)
			suite.expectRules(rule)

			decision, err := suite.sut.Evaluate(ctx, &payment_interfaces.PaymentReceiveAccessCredentials{
				PaymentSignature: header,
			})

			assert.NoError(t, err)
			if assert.NotNil(t, decision.Nonce) {
				assert.Equal(t, x402TestNonceDecimal(t), decision.Nonce.Value)
				// x402TestAuthorization signs a validBefore 60 seconds out.
				assert.WithinDuration(t, time.Now().Add(60*time.Second), decision.Nonce.ExpiresAt, 5*time.Second)
			}
		})
	})
}

// x402TestNonceDecimal is x402TestAuthorization's hex nonce in decimal.
func paidRequirements(
	t *testing.T,
	decision *payment_interfaces.PaymentReceiveAccessDecision,
) *x402.PaymentRequirements {
	t.Helper()
	var requirements x402.PaymentRequirements
	assert.NoError(t, json.Unmarshal(decision.Payment.Requirements, &requirements))
	return &requirements
}

func x402TestNonceDecimal(t *testing.T) string {
	t.Helper()

	nonce, ok := new(
		big.Int,
	).SetString(strings.TrimPrefix(x402TestAuthorization("", x402TestAcceptOption()).Nonce, "0x"), 16)
	assert.True(t, ok)
	return nonce.String()
}
