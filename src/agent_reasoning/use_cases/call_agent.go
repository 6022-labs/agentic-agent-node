package use_cases

import (
	"context"
	"net/url"
	"strings"

	identity_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_identity/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
	"github.com/6022-labs/agentic-agent-node/src/common/x402"
	"github.com/samber/lo"
)

// defaultA2APath is where a 6022 agent answers behind its nginx /api prefix when its card is unusable.
const defaultA2APath = "/api/a2a"

// signableExtraKeys are the 402 extra fields SignX402PaymentRequest reads.
var signableExtraKeys = []string{"assetTransferMethod", "name", "version"}

// CallAgent runs one A2A turn, signing in when the peer offers sign-in-with-x; paying is a separate decision.
type CallAgent struct {
	a2aRequester interfaces.A2ARequesterInterface
	eip191Signer identity_interfaces.Eip191SignerInterface
}

func NewCallAgent(
	a2aRequester interfaces.A2ARequesterInterface,
	eip191Signer identity_interfaces.Eip191SignerInterface,
) *CallAgent {
	return &CallAgent{a2aRequester: a2aRequester, eip191Signer: eip191Signer}
}

func (u *CallAgent) Execute(
	ctx context.Context,
	request *requests.CallAgentRequest,
) (*responses.CallAgentResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	endpointUrl, agentName := u.resolveEndpoint(ctx, request.Url)

	reply, paymentRequired, err := u.a2aRequester.SendMessage(
		ctx,
		endpointUrl,
		request.Message,
		request.ContextId,
		&interfaces.A2ACredentials{PaymentSignature: request.PaymentSignature},
	)
	if err != nil {
		return nil, errors.NewUnavailableError("agent_call_failed", "the agent could not be reached", err)
	}

	// A signed payment already identifies the caller; signing in then would only spend a second turn.
	if paymentRequired != nil && len(request.PaymentSignature) == 0 {
		signInWithXChallenge := paymentRequired.SignInWithX()
		if signInWithXChallenge != nil {
			signInWithX, err := u.signInWithX(ctx, endpointUrl, signInWithXChallenge)
			if err != nil {
				return nil, err
			}
			if len(signInWithX) != 0 {
				reply, paymentRequired, err = u.a2aRequester.SendMessage(
					ctx,
					endpointUrl,
					request.Message,
					request.ContextId,
					&interfaces.A2ACredentials{SignInWithX: signInWithX},
				)
				if err != nil {
					return nil, errors.NewUnavailableError("agent_call_failed", "the agent could not be reached", err)
				}
			}
		}
	}

	if paymentRequired != nil {
		return &responses.CallAgentResponse{
			Status:          responses.CallAgentStatusPaymentRequired,
			EndpointUrl:     endpointUrl,
			AgentName:       agentName,
			PaymentRequired: u.toPaymentRequiredResponse(paymentRequired),
		}, nil
	}
	if reply == nil {
		return nil, errors.NewUnavailableError("agent_call_failed", "the agent returned no reply", nil)
	}

	return &responses.CallAgentResponse{
		Status:      responses.CallAgentStatusOk,
		EndpointUrl: endpointUrl,
		AgentName:   agentName,
		Text:        reply.Text,
		ContextId:   reply.ContextId,
	}, nil
}

// resolveEndpoint prefers the card's JSONRPC url; a peer whose card is unusable still answers at the default path.
func (u *CallAgent) resolveEndpoint(ctx context.Context, baseUrl string) (endpointUrl string, agentName string) {
	card, err := u.a2aRequester.FetchAgentCard(ctx, baseUrl)
	if err != nil || card == nil {
		return baseUrl + defaultA2APath, ""
	}
	// The payment header travels on this request, so a card may move the endpoint within its origin only.
	if len(strings.TrimSpace(card.EndpointUrl)) == 0 || !u.sameOrigin(baseUrl, card.EndpointUrl) {
		return baseUrl + defaultA2APath, card.Name
	}
	return card.EndpointUrl, card.Name
}

// signInWithX answers the peer's challenge; "" when this agent may not answer it.
func (u *CallAgent) signInWithX(
	ctx context.Context,
	endpointUrl string,
	challenge *x402.SignInWithXChallenge,
) (string, error) {
	if !u.isChallengeFor(endpointUrl, &challenge.Info) || challenge.Info.Validate() != nil {
		return "", nil
	}
	chain, found := lo.Find(challenge.SupportedChains, func(chain x402.SignInWithXChain) bool {
		_, err := helpers.ParseCaip2(chain.ChainId)
		return chain.Type == x402.SignInWithXTypeEip191 && err == nil
	})
	if !found {
		return "", nil
	}
	chainId, _ := helpers.ParseCaip2(chain.ChainId)

	address, err := u.eip191Signer.WalletAddress(ctx)
	if err != nil {
		return "", errors.NewInternalError("agent_sign_in_failed", err)
	}
	message := x402.BuildSignInWithXMessage(&challenge.Info, address.Hex(), chainId)
	signature, err := u.eip191Signer.SignMessage(ctx, message)
	if err != nil {
		return "", errors.NewInternalError("agent_sign_in_failed", err)
	}
	header, err := x402.EncodeBase64Json(&x402.SignInWithXProof{
		SignInWithXInfo: challenge.Info,
		Address:         address.Hex(),
		ChainId:         chain.ChainId,
		Type:            chain.Type,
		Signature:       signature,
	})
	if err != nil {
		return "", errors.NewInternalError("agent_sign_in_failed", err)
	}
	return header, nil
}

// isChallengeFor holds when the challenge names the endpoint being called, so no peer can relay another's.
func (u *CallAgent) isChallengeFor(endpointUrl string, info *x402.SignInWithXInfo) bool {
	endpoint, err := url.Parse(endpointUrl)
	if err != nil {
		return false
	}
	if !strings.EqualFold(info.Domain, endpoint.Host) {
		return false
	}
	return u.sameOrigin(endpointUrl, info.Uri)
}

func (u *CallAgent) sameOrigin(baseUrl string, endpointUrl string) bool {
	base, err := url.Parse(baseUrl)
	if err != nil {
		return false
	}
	endpoint, err := url.Parse(endpointUrl)
	if err != nil || endpoint.User != nil {
		return false
	}
	return u.origin(base) == u.origin(endpoint)
}

// origin spells the default port out, so https://peer and https://peer:443 compare equal.
func (u *CallAgent) origin(parsed *url.URL) string {
	scheme := strings.ToLower(parsed.Scheme)
	port := parsed.Port()
	if len(port) == 0 {
		port = map[string]string{"http": "80", "https": "443"}[scheme]
	}
	return scheme + "://" + strings.ToLower(parsed.Hostname()) + ":" + port
}

// signableExtra keeps the string keys sign_x402_payment reads; the rest is peer data the model has no use for.
func (u *CallAgent) signableExtra(extra map[string]any) map[string]any {
	kept := make(map[string]any, len(signableExtraKeys))
	for _, key := range signableExtraKeys {
		if value, ok := extra[key].(string); ok {
			kept[key] = value
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return kept
}

func (u *CallAgent) toPaymentRequiredResponse(
	paymentRequired *x402.PaymentRequired,
) *responses.PaymentRequiredResponse {
	accepts := make([]responses.PaymentRequirementResponse, 0, len(paymentRequired.Accepts))
	for _, accept := range paymentRequired.Accepts {
		accepts = append(accepts, responses.PaymentRequirementResponse{
			Scheme:            accept.Scheme,
			Network:           accept.Network,
			Amount:            accept.Amount,
			Asset:             accept.Asset,
			PayTo:             accept.PayTo,
			MaxTimeoutSeconds: accept.MaxTimeoutSeconds,
			Extra:             u.signableExtra(accept.Extra),
		})
	}
	return &responses.PaymentRequiredResponse{
		X402Version: paymentRequired.X402Version,
		Resource:    paymentRequired.Resource.Url,
		Error:       paymentRequired.Error,
		Accepts:     accepts,
	}
}
