package services

import (
	"context"
	"encoding/json"
	"errors"
	"math/big"
	"strconv"
	"strings"
	"time"

	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	payment_helpers "github.com/6022-labs/agentic-agent-node/src/agent_payment/helpers"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/repositories"
	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
	"github.com/ethereum/go-ethereum/common"
	"github.com/samber/lo"
)

// signerClockAheadTolerance lets a signer whose clock runs ahead still sign for the full maxTimeoutSeconds.
const signerClockAheadTolerance = 30 * time.Second

// x402ReceiveOffer pairs a price with the token it settles in.
type x402ReceiveOffer struct {
	config *models.PaymentReceiveRuleX402Config
	price  *models.PaymentReceiveRulePrice
}

// X402PaymentReceivePolicyEvaluator decides receive access; the gateway only executes the verdict.
type X402PaymentReceivePolicyEvaluator struct {
	paymentReceivePolicyProvider           payment_interfaces.PaymentReceivePolicyProviderInterface
	paymentReceiveRuleRepository           repositories.PaymentReceiveRuleRepositoryInterface
	paymentReceiveRuleX402ConfigRepository repositories.PaymentReceiveRuleX402ConfigRepositoryInterface
	paymentReceiveRulePriceRepository      repositories.PaymentReceiveRulePriceRepositoryInterface
	x402PaymentVerifier                    payment_interfaces.X402PaymentVerifierInterface
	agentCollectionMembershipVerifier      identity_interfaces.AgentCollectionMembershipVerifierInterface
	paymentReceiveSettings                 *runtime_common_settings.PaymentReceiveSettings
}

func NewX402PaymentReceivePolicyEvaluator(
	paymentReceivePolicyProvider payment_interfaces.PaymentReceivePolicyProviderInterface,
	paymentReceiveRuleRepository repositories.PaymentReceiveRuleRepositoryInterface,
	paymentReceiveRuleX402ConfigRepository repositories.PaymentReceiveRuleX402ConfigRepositoryInterface,
	paymentReceiveRulePriceRepository repositories.PaymentReceiveRulePriceRepositoryInterface,
	x402PaymentVerifier payment_interfaces.X402PaymentVerifierInterface,
	agentCollectionMembershipVerifier identity_interfaces.AgentCollectionMembershipVerifierInterface,
	paymentReceiveSettings *runtime_common_settings.PaymentReceiveSettings,
) *X402PaymentReceivePolicyEvaluator {
	return &X402PaymentReceivePolicyEvaluator{
		paymentReceivePolicyProvider:           paymentReceivePolicyProvider,
		paymentReceiveRuleRepository:           paymentReceiveRuleRepository,
		paymentReceiveRuleX402ConfigRepository: paymentReceiveRuleX402ConfigRepository,
		paymentReceiveRulePriceRepository:      paymentReceiveRulePriceRepository,
		x402PaymentVerifier:                    x402PaymentVerifier,
		agentCollectionMembershipVerifier:      agentCollectionMembershipVerifier,
		paymentReceiveSettings:                 paymentReceiveSettings,
	}
}

func (e *X402PaymentReceivePolicyEvaluator) Evaluate(
	ctx context.Context,
	credentials *payment_interfaces.PaymentReceiveAccessCredentials,
) (*payment_interfaces.PaymentReceiveAccessDecision, error) {
	offers, err := e.loadOffers(ctx)
	if err != nil {
		return nil, err
	}

	// A proven caller only ever buys free access; anything priced needs a signature.
	if len(credentials.Address) != 0 {
		free, err := e.matchesFreeOffer(offers, common.HexToAddress(credentials.Address))
		if free {
			return &payment_interfaces.PaymentReceiveAccessDecision{
				Outcome: enums.PaymentReceiveAccessOutcomeFree,
				Payer:   common.HexToAddress(credentials.Address).Hex(),
				Accepts: e.advertisedRequirements(offers),
				Nonce:   e.addressProofNonce(credentials),
			}, nil
		}
		// A failed collection read only matters if no signature decides the call.
		if err != nil && len(credentials.PaymentSignature) == 0 {
			return nil, err
		}
	}

	if len(credentials.PaymentSignature) == 0 {
		return e.paymentRequired(offers, ""), nil
	}

	payload, err := x402.DecodePaymentPayload(credentials.PaymentSignature)
	if err != nil {
		return e.paymentRequired(offers, "malformed_payment_signature"), nil
	}

	candidates := e.matchConfigs(offers, payload)
	if len(candidates) == 0 {
		return e.paymentRequired(offers, "no_matching_payment_requirements"), nil
	}

	payer, recovered, err := e.recoverAgainstCandidates(payload, candidates)
	if errors.Is(err, payment_interfaces.ErrX402AuthorizationExpired) {
		return e.paymentRequired(offers, "authorization_expired"), nil
	}
	if err != nil {
		return e.paymentRequired(offers, "invalid_payment_signature"), nil
	}

	nonce, err := e.signedNonce(payload)
	if err != nil {
		return e.paymentRequired(offers, "invalid_payment_signature"), nil
	}
	// The nonce is kept until the signature expires, so a far expiry would pin its row indefinitely.
	maxValidity := time.Duration(
		e.paymentReceiveSettings.Facilitators.MaxTimeoutSecondsFor(payload.Accepted.Network),
	) * time.Second
	if nonce.ExpiresAt.After(time.Now().Add(maxValidity + signerClockAheadTolerance)) {
		return e.paymentRequired(offers, "authorization_validity_too_long"), nil
	}

	entitled, membershipErr := e.entitledOffers(offers, recovered, payer, payload)
	if lo.ContainsBy(entitled, func(offer *x402ReceiveOffer) bool { return offer.price.IsFree() }) {
		return &payment_interfaces.PaymentReceiveAccessDecision{
			Outcome: enums.PaymentReceiveAccessOutcomeFree,
			Payer:   payer.Hex(),
			Accepts: e.advertisedRequirements(offers),
			Nonce:   nonce,
		}, nil
	}
	settled, found := lo.Find(entitled, func(offer *x402ReceiveOffer) bool { return e.paysExactly(payload, offer) })
	if !found {
		// An unread collection might have entitled the payer.
		if membershipErr != nil {
			return nil, membershipErr
		}
		if len(entitled) == 0 {
			return e.paymentRequired(offers, "no_matching_payment_requirements"), nil
		}
		return e.paymentRequired(offers, "invalid_exact_evm_payload_authorization_value_mismatch"), nil
	}

	payment, err := e.toPayment(payload, settled)
	if err != nil {
		return nil, err
	}
	return &payment_interfaces.PaymentReceiveAccessDecision{
		Outcome: enums.PaymentReceiveAccessOutcomePayable,
		Payer:   payer.Hex(),
		Accepts: e.advertisedRequirements(offers),
		Payment: payment,
		Nonce:   nonce,
	}, nil
}

func (e *X402PaymentReceivePolicyEvaluator) toPayment(
	payload *x402.PaymentPayload,
	offer *x402ReceiveOffer,
) (*payment_interfaces.PaymentReceivePayment, error) {
	encodedPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, apperrors.NewInternalError("access_evaluation_failed", err)
	}
	encodedRequirements, err := json.Marshal(e.toPaymentRequirements(*offer))
	if err != nil {
		return nil, apperrors.NewInternalError("access_evaluation_failed", err)
	}
	return &payment_interfaces.PaymentReceivePayment{
		Method:       enums.PaymentMethodX402,
		Payload:      encodedPayload,
		Requirements: encodedRequirements,
	}, nil
}

// addressProofNonce is nil for an address proven without a single-use proof.
func (e *X402PaymentReceivePolicyEvaluator) addressProofNonce(
	credentials *payment_interfaces.PaymentReceiveAccessCredentials,
) *payment_interfaces.PaymentReceiveSignedNonce {
	if credentials.AddressProof == nil {
		return nil
	}
	return &payment_interfaces.PaymentReceiveSignedNonce{
		Value:     credentials.AddressProof.Nonce,
		ExpiresAt: credentials.AddressProof.ExpiresAt,
	}
}

// signedNonce reads the nonce in decimal, so its hex spellings can't pass as different nonces.
func (e *X402PaymentReceivePolicyEvaluator) signedNonce(
	payload *x402.PaymentPayload,
) (*payment_interfaces.PaymentReceiveSignedNonce, error) {
	raw := payload.Nonce()
	value, ok := new(big.Int), false
	if strings.HasPrefix(raw, "0x") || strings.HasPrefix(raw, "0X") {
		value, ok = value.SetString(raw[2:], 16)
	} else {
		value, ok = value.SetString(raw, 10)
	}
	if !ok || value.Sign() < 0 {
		return nil, errors.New("authorization nonce is not a number")
	}
	validBefore, ok := new(big.Int).SetString(payload.ValidBefore(), 10)
	if !ok || !validBefore.IsInt64() {
		return nil, errors.New("authorization expiry is not a unix time")
	}
	return &payment_interfaces.PaymentReceiveSignedNonce{
		Value:     value.String(),
		ExpiresAt: time.Unix(validBefore.Int64(), 0),
	}, nil
}

// loadOffers lists every x402 price; a pre-mint agent has none.
func (e *X402PaymentReceivePolicyEvaluator) loadOffers(ctx context.Context) ([]x402ReceiveOffer, error) {
	policy, _, err := e.paymentReceivePolicyProvider.Ensure(ctx)
	if err != nil {
		var conflictError *apperrors.ConflictError
		if errors.As(err, &conflictError) {
			return nil, nil
		}
		return nil, err
	}

	rules, err := e.paymentReceiveRuleRepository.ListByPolicyId(ctx, policy.Id)
	if err != nil {
		return nil, apperrors.NewInternalError("access_evaluation_failed", err)
	}

	offers := []x402ReceiveOffer{}
	for i := range rules {
		if rules[i].Method != enums.PaymentMethodX402 {
			continue
		}
		config, err := e.paymentReceiveRuleX402ConfigRepository.GetByRuleId(ctx, rules[i].Id)
		if err != nil {
			return nil, apperrors.NewInternalError("access_evaluation_failed", err)
		}
		// A rule with no matcher describes nothing, so it entitles nobody.
		if config == nil {
			continue
		}
		prices, err := e.paymentReceiveRulePriceRepository.ListByRuleId(ctx, rules[i].Id)
		if err != nil {
			return nil, apperrors.NewInternalError("access_evaluation_failed", err)
		}
		config.PaymentReceiveRule = rules[i]
		for j := range prices {
			offers = append(offers, x402ReceiveOffer{config: config, price: &prices[j]})
		}
	}
	return offers, nil
}

func (e *X402PaymentReceivePolicyEvaluator) paymentRequired(
	offers []x402ReceiveOffer,
	errorCode string,
) *payment_interfaces.PaymentReceiveAccessDecision {
	return &payment_interfaces.PaymentReceiveAccessDecision{
		Outcome:   enums.PaymentReceiveAccessOutcomePaymentRequired,
		ErrorCode: errorCode,
		Accepts:   e.advertisedRequirements(offers),
	}
}

// advertisedRequirements lists public settleable prices; scoped ones would leak their patterns.
func (e *X402PaymentReceivePolicyEvaluator) advertisedRequirements(
	offers []x402ReceiveOffer,
) []x402.PaymentRequirements {
	accepts := []x402.PaymentRequirements{}
	for i := range offers {
		if !e.isPublic(offers[i].price) || e.unsettleablePaidOffer(offers[i]) {
			continue
		}
		accepts = append(accepts, *e.toPaymentRequirements(offers[i]))
	}
	return accepts
}

func (e *X402PaymentReceivePolicyEvaluator) isPublic(price *models.PaymentReceiveRulePrice) bool {
	for _, pattern := range price.AddressPatterns {
		if pattern == payment_helpers.EveryonePattern {
			return true
		}
	}
	return false
}

// matchesFreeOffer returns the first failed collection read alongside a miss.
func (e *X402PaymentReceivePolicyEvaluator) matchesFreeOffer(
	offers []x402ReceiveOffer,
	address common.Address,
) (bool, error) {
	var membershipErr error
	for i := range offers {
		if !offers[i].price.IsFree() {
			continue
		}
		if offers[i].price.Matches(address.Hex()) {
			return true, nil
		}
		admitted, err := e.admitsByCollection(offers[i].price, address)
		if err != nil {
			membershipErr = lo.Ternary(membershipErr == nil, err, membershipErr)
			continue
		}
		if admitted {
			return true, nil
		}
	}
	return false, membershipErr
}

func (e *X402PaymentReceivePolicyEvaluator) admitsByCollection(
	price *models.PaymentReceiveRulePrice,
	address common.Address,
) (bool, error) {
	for _, collection := range price.Collections {
		member, err := e.isCollectionMember(collection, address)
		if err != nil {
			return false, apperrors.NewUnavailableError(
				"collection_membership_unavailable",
				"could not read collection membership",
				err,
			)
		}
		if member {
			return true, nil
		}
	}
	return false, nil
}

func (e *X402PaymentReceivePolicyEvaluator) isCollectionMember(
	collection models.PaymentReceiveRulePriceCollection,
	address common.Address,
) (bool, error) {
	chainId, err := helpers.ParseCaip2(collection.Network)
	if err != nil {
		return false, err
	}
	return e.agentCollectionMembershipVerifier.IsMember(
		strconv.FormatUint(chainId, 10),
		common.HexToAddress(collection.Address),
		address,
	)
}

// matchConfigs returns the tokens the payload could pay, once each.
func (e *X402PaymentReceivePolicyEvaluator) matchConfigs(
	offers []x402ReceiveOffer,
	payload *x402.PaymentPayload,
) []*models.PaymentReceiveRuleX402Config {
	if payload.Accepted.Scheme != x402.SchemeExact {
		return nil
	}
	if !common.IsHexAddress(payload.RecipientAddress()) {
		return nil
	}
	to := common.HexToAddress(payload.RecipientAddress())

	var candidates []*models.PaymentReceiveRuleX402Config
	for i := range offers {
		config := offers[i].config
		if config.Network != payload.Accepted.Network || common.HexToAddress(config.PayTo) != to {
			continue
		}
		if !lo.Contains(candidates, config) {
			candidates = append(candidates, config)
		}
	}
	return candidates
}

func (e *X402PaymentReceivePolicyEvaluator) recoverAgainstCandidates(
	payload *x402.PaymentPayload,
	candidates []*models.PaymentReceiveRuleX402Config,
) (common.Address, []*models.PaymentReceiveRuleX402Config, error) {
	var payer common.Address
	var recovered []*models.PaymentReceiveRuleX402Config
	var lastErr error
	for i := range candidates {
		address, err := e.x402PaymentVerifier.RecoverPayer(payload, candidates[i])
		if errors.Is(err, payment_interfaces.ErrX402AuthorizationExpired) {
			return common.Address{}, nil, err
		}
		if err != nil {
			lastErr = err
			continue
		}
		payer = address
		recovered = append(recovered, candidates[i])
	}
	if len(recovered) == 0 {
		return common.Address{}, nil, lastErr
	}
	return payer, recovered, nil
}

// entitledOffers reads collections only for free prices and the signed one.
func (e *X402PaymentReceivePolicyEvaluator) entitledOffers(
	offers []x402ReceiveOffer,
	recovered []*models.PaymentReceiveRuleX402Config,
	payer common.Address,
	payload *x402.PaymentPayload,
) ([]*x402ReceiveOffer, error) {
	var entitled []*x402ReceiveOffer
	var membershipErr error
	for i := range offers {
		candidate := &offers[i]
		if !lo.Contains(recovered, candidate.config) {
			continue
		}
		if _, ok := new(big.Int).SetString(candidate.price.Price, 10); !ok || e.unsettleablePaidOffer(*candidate) {
			continue
		}
		if candidate.price.Matches(payer.Hex()) {
			entitled = append(entitled, candidate)
			continue
		}
		if !candidate.price.IsFree() && !e.paysExactly(payload, candidate) {
			continue
		}
		admitted, err := e.admitsByCollection(candidate.price, payer)
		if err != nil {
			membershipErr = lo.Ternary(membershipErr == nil, err, membershipErr)
			continue
		}
		if admitted {
			entitled = append(entitled, candidate)
		}
	}
	return entitled, membershipErr
}

// unsettleablePaidOffer is a paid price whose network has no facilitator — never advertised or honored.
func (e *X402PaymentReceivePolicyEvaluator) unsettleablePaidOffer(offer x402ReceiveOffer) bool {
	_, hasFacilitator := e.paymentReceiveSettings.Facilitators.BaseUrlFor(offer.config.Network)
	return !offer.price.IsFree() && !hasFacilitator
}

// paysExactly holds when the signed value and the echoed accepted amount both equal the price, as exact requires.
func (e *X402PaymentReceivePolicyEvaluator) paysExactly(payload *x402.PaymentPayload, offer *x402ReceiveOffer) bool {
	// The rule's own method, not whichever field is present.
	signed := payload.AmountFor(offer.config.AssetTransferMethod.String())
	value, valueOk := new(big.Int).SetString(signed, 10)
	price, priceOk := new(big.Int).SetString(offer.price.Price, 10)
	// Compared as text, as the facilitator does; stored prices are canonical decimals.
	return valueOk && priceOk && value.Cmp(price) == 0 && payload.Accepted.Amount == offer.price.Price
}

func (e *X402PaymentReceivePolicyEvaluator) toPaymentRequirements(offer x402ReceiveOffer) *x402.PaymentRequirements {
	// assetTransferMethod tells the client how to sign; eip3009 also needs the token's EIP-712 domain.
	extra := map[string]any{"assetTransferMethod": offer.config.AssetTransferMethod.String()}
	if offer.config.AssetTransferMethod != enums.AssetTransferMethodPermit2 {
		extra["name"] = lo.FromPtr(offer.config.Eip712Name)
		extra["version"] = lo.FromPtr(offer.config.Eip712Version)
	}
	return &x402.PaymentRequirements{
		Scheme:  x402.SchemeExact,
		Network: offer.config.Network,
		Amount:  offer.price.Price,
		// Stored lowercased; clients get the checksummed form.
		Asset: common.HexToAddress(offer.config.Asset).Hex(),
		PayTo: offer.config.PayTo,
		// Free prices advertise it too: the evaluator refuses a signature that outlives it.
		MaxTimeoutSeconds: e.paymentReceiveSettings.Facilitators.MaxTimeoutSecondsFor(offer.config.Network),
		Extra:             extra,
	}
}
