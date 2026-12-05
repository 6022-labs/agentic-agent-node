package use_cases

import (
	"context"
	"errors"
	"slices"
	"sort"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
	core_settings "github.com/6022-labs/agentic-agent-node/src/gateway/core/settings"
	identity_settings "github.com/6022-labs/agentic-agent-node/src/gateway/identity/settings"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/models"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/gateway/payment/use_cases/responses"
	"go.uber.org/dig"
)

type AuthorizeCallerAccessInterface interface {
	// Execute proves who the caller is, then asks the runtime whether that caller may reach the gated route.
	Execute(
		ctx context.Context,
		request *requests.AuthorizeCallerAccessRequest,
	) (*responses.CallerAccessResponse, error)
}

// AuthorizeCallerAccess proves the caller with the first resolver that can; the runtime alone decides access.
type AuthorizeCallerAccess struct {
	callerResolvers            []core_interfaces.CallerResolverInterface
	signInWithXChallenger      core_interfaces.SignInWithXChallengerInterface
	paymentReceiveAccessClient interfaces.PaymentReceiveAccessClientInterface
	gatewaySettings            *core_settings.GatewaySettings
	agentIdentitySettings      *identity_settings.AgentIdentitySettings
}

type NewAuthorizeCallerAccessParams struct {
	dig.In

	CallerResolvers            []core_interfaces.CallerResolverInterface `group:"gateway_caller_resolvers"`
	SignInWithXChallenger      core_interfaces.SignInWithXChallengerInterface
	PaymentReceiveAccessClient interfaces.PaymentReceiveAccessClientInterface
	GatewaySettings            *core_settings.GatewaySettings
	AgentIdentitySettings      *identity_settings.AgentIdentitySettings
}

func NewAuthorizeCallerAccess(params NewAuthorizeCallerAccessParams) *AuthorizeCallerAccess {
	// dig groups are unordered, so each resolver states its place.
	callerResolvers := slices.Clone(params.CallerResolvers)
	sort.SliceStable(callerResolvers, func(i, j int) bool {
		return callerResolvers[i].Priority() < callerResolvers[j].Priority()
	})
	return &AuthorizeCallerAccess{
		callerResolvers:            callerResolvers,
		signInWithXChallenger:      params.SignInWithXChallenger,
		paymentReceiveAccessClient: params.PaymentReceiveAccessClient,
		gatewaySettings:            params.GatewaySettings,
		agentIdentitySettings:      params.AgentIdentitySettings,
	}
}

func (u *AuthorizeCallerAccess) Execute(
	ctx context.Context,
	request *requests.AuthorizeCallerAccessRequest,
) (*responses.CallerAccessResponse, error) {
	if err := request.ValidateAndSanitize(); err != nil {
		return nil, err
	}

	caller, refusalCode, err := u.resolveCaller(&core_interfaces.CallerCredentials{
		RoutePath:     request.RoutePath,
		Authorization: request.Authorization,
		SignInWithX:   request.SignInWithX,
	})
	if err != nil {
		return nil, err
	}
	credentials := &models.ExternalPaymentReceiveAccessCredentials{PaymentSignature: request.PaymentSignature}
	if caller != nil {
		credentials.Address = caller.Address
		if caller.Proof != nil {
			credentials.AddressProof = &models.ExternalPaymentReceiveAddressProof{
				Nonce:     caller.Proof.Nonce,
				ExpiresAt: caller.Proof.ExpiresAt,
			}
		}
	}

	decision, err := u.paymentReceiveAccessClient.Authorize(ctx, credentials)
	var unavailableError *apperrors.UnavailableError
	if errors.As(err, &unavailableError) && unavailableError.Code == apperrors.FacilitatorUnavailableCode {
		return nil, err
	}
	if err != nil {
		// This route is unauthenticated and the runtime's text can carry schema detail.
		return nil, apperrors.NewUnavailableError(
			"access_decision_unavailable",
			"the access decision is unavailable",
			err,
		)
	}

	response := &responses.CallerAccessResponse{ExternalPaymentReceiveAccessDecision: decision}
	if decision.Outcome != models.PaymentReceiveAccessOutcomePaymentRequired {
		return response, nil
	}
	if len(decision.ErrorCode) == 0 {
		decision.ErrorCode = refusalCode
	}
	// The same public URL the agent card and the sign-in challenge name.
	response.ResourceUrl = u.agentIdentitySettings.RuntimeUrl + u.gatewaySettings.PublicPrefix + request.RoutePath
	// The challenge is optional, so failing to issue it must not turn the 402 into an error.
	if challenge, err := u.signInWithXChallenger.Challenge(ctx, request.RoutePath); err == nil {
		response.SignInWithX = challenge
	}
	return response, nil
}

// resolveCaller returns the first proven caller, else the first refusal's code: a refused proof still lets them pay.
func (u *AuthorizeCallerAccess) resolveCaller(
	credentials *core_interfaces.CallerCredentials,
) (*core_interfaces.ResolvedCaller, string, error) {
	refusalCode := ""
	for _, callerResolver := range u.callerResolvers {
		caller, err := callerResolver.Resolve(credentials)
		var unauthorizedError *apperrors.UnauthorizedError
		switch {
		case errors.As(err, &unauthorizedError):
			if len(refusalCode) == 0 {
				refusalCode = unauthorizedError.Code
			}
		case err != nil:
			return nil, "", err
		case caller != nil:
			return caller, "", nil
		}
	}
	return nil, refusalCode, nil
}
