package use_cases

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"strings"

	identity_models "github.com/6022-labs/agentic-agent-node/src/agent_identity/models"
	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/repositories"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	runtime_common_interfaces "github.com/6022-labs/agentic-agent-node/src/runtime_common/services/interfaces"
	"github.com/ethereum/go-ethereum/common"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

// AbstractPaymentUseCase carries what every receive use case needs; materialization lives in the provider.
type AbstractPaymentUseCase struct {
	paymentReceivePolicyProvider      payment_interfaces.PaymentReceivePolicyProviderInterface
	paymentReceiveRuleRepository      repositories.PaymentReceiveRuleRepositoryInterface
	paymentReceiveRulePriceRepository repositories.PaymentReceiveRulePriceRepositoryInterface
	paymentReceiveMethodStrategies    payment_interfaces.PaymentReceiveMethodStrategiesInterface
	unitOfWorkFactory                 runtime_common_interfaces.UnitOfWorkFactoryInterface
}

func NewAbstractPaymentUseCase(
	paymentReceivePolicyProvider payment_interfaces.PaymentReceivePolicyProviderInterface,
	paymentReceiveRuleRepository repositories.PaymentReceiveRuleRepositoryInterface,
	paymentReceiveRulePriceRepository repositories.PaymentReceiveRulePriceRepositoryInterface,
	paymentReceiveMethodStrategies payment_interfaces.PaymentReceiveMethodStrategiesInterface,
	unitOfWorkFactory runtime_common_interfaces.UnitOfWorkFactoryInterface,
) *AbstractPaymentUseCase {
	return &AbstractPaymentUseCase{
		paymentReceivePolicyProvider:      paymentReceivePolicyProvider,
		paymentReceiveRuleRepository:      paymentReceiveRuleRepository,
		paymentReceiveRulePriceRepository: paymentReceiveRulePriceRepository,
		paymentReceiveMethodStrategies:    paymentReceiveMethodStrategies,
		unitOfWorkFactory:                 unitOfWorkFactory,
	}
}

func (u *AbstractPaymentUseCase) ensurePaymentReceivePolicy(
	ctx context.Context,
) (*models.PaymentReceivePolicy, *identity_models.Agent, error) {
	return u.paymentReceivePolicyProvider.Ensure(ctx)
}

// claimAsset fails when another rule already prices the token; ruleId may already own it.
func (u *AbstractPaymentUseCase) claimAsset(
	ctx context.Context,
	strategy payment_interfaces.PaymentReceiveMethodStrategyInterface,
	policyId uuid.UUID,
	ruleId uuid.UUID,
	config json.RawMessage,
) error {
	ownerId, err := strategy.RuleIdForAsset(ctx, policyId, config)
	if err != nil {
		return errors.NewInternalError("rule_lookup_failed", err)
	}
	if ownerId != uuid.Nil && ownerId != ruleId {
		return errors.NewConflictError("asset_already_has_rule", "another rule already prices this asset")
	}
	return nil
}

func (u *AbstractPaymentUseCase) createPrices(
	ctx context.Context,
	ruleId uuid.UUID,
	requested []requests.SavePaymentReceiveRulePriceRequest,
) ([]models.PaymentReceiveRulePrice, error) {
	prices := make([]models.PaymentReceiveRulePrice, 0, len(requested))
	for i := range requested {
		price, err := u.paymentReceiveRulePriceRepository.Create(ctx, &models.PaymentReceiveRulePrice{
			PaymentReceiveRuleId: ruleId,
			Price:                requested[i].Price,
			AddressPatterns:      requested[i].AddressPatterns,
			Collections:          u.toCollections(requested[i].Collections),
		})
		if err != nil {
			return nil, err
		}
		prices = append(prices, *price)
	}
	return prices, nil
}

func (u *AbstractPaymentUseCase) toCollections(
	requested []requests.SavePaymentReceiveRulePriceCollectionRequest,
) []models.PaymentReceiveRulePriceCollection {
	collections := make([]models.PaymentReceiveRulePriceCollection, 0, len(requested))
	for i := range requested {
		collections = append(collections, models.PaymentReceiveRulePriceCollection{
			Network: requested[i].Network,
			Address: requested[i].Address,
		})
	}
	return collections
}

// verifyCollections has identity read the requested collections and names the failing one in a ValidationError.
func (u *AbstractPaymentUseCase) verifyCollections(
	agentCollectionVerifier identity_interfaces.AgentCollectionVerifierInterface,
	prices []requests.SavePaymentReceiveRulePriceRequest,
) error {
	fields := lo.FlatMap(prices, func(price requests.SavePaymentReceiveRulePriceRequest, i int) []string {
		return lo.Times(len(price.Collections), func(j int) string {
			return fmt.Sprintf("prices[%d].collections[%d]", i, j)
		})
	})
	collections := lo.FlatMap(
		prices,
		func(price requests.SavePaymentReceiveRulePriceRequest, _ int) []identity_models.AgentCollectionRef {
			return lo.Map(
				price.Collections,
				func(collection requests.SavePaymentReceiveRulePriceCollectionRequest, _ int) identity_models.AgentCollectionRef {
					// The request already canonicalized the network to eip155:<chainId>.
					return identity_models.AgentCollectionRef{
						ChainId: strings.TrimPrefix(collection.Network, helpers.Caip2Eip155Prefix),
						Address: common.HexToAddress(collection.Address),
					}
				},
			)
		},
	)

	if len(collections) == 0 {
		return nil
	}

	failed, err := agentCollectionVerifier.VerifyAll(collections)
	switch {
	case stderrors.Is(err, errors.ErrCollectionChainUnreachable):
		return errors.NewValidationError(fields[failed]+".network", err.Error())
	case stderrors.Is(err, errors.ErrUnknownCollection):
		return errors.NewValidationError(fields[failed]+".address", err.Error())
	}
	return err
}
