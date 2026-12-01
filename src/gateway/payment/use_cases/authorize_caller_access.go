package use_cases

import (
	"context"
	"slices"
	"sort"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	core_interfaces "github.com/6022-labs/agentic-agent-node/src/gateway/core/services/interfaces"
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
	paymentReceiveAccessClient interfaces.PaymentReceiveAccessClientInterface
}

type NewAuthorizeCallerAccessParams struct {
	dig.In

	CallerResolvers            []core_interfaces.CallerResolverInterface `group:"gateway_caller_resolvers"`
	PaymentReceiveAccessClient interfaces.PaymentReceiveAccessClientInterface
}

func NewAuthorizeCallerAccess(params NewAuthorizeCallerAccessParams) *AuthorizeCallerAccess {
	// dig groups are unordered, so each resolver states its place.
	callerResolvers := slices.Clone(params.CallerResolvers)
	sort.SliceStable(callerResolvers, func(i, j int) bool {
		return callerResolvers[i].Priority() < callerResolvers[j].Priority()
	})
	return &AuthorizeCallerAccess{
		callerResolvers:            callerResolvers,
		paymentReceiveAccessClient: params.PaymentReceiveAccessClient,
	}
}

func (u *AuthorizeCallerAccess) Execute(
	ctx context.Context,
	request *requests.AuthorizeCallerAccessRequest,
) (*responses.CallerAccessResponse, error) {
	caller, err := u.resolveCaller(&core_interfaces.CallerCredentials{Authorization: request.Authorization})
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
	if err != nil {
		// This route is unauthenticated and the runtime's text can carry schema detail.
		return nil, apperrors.NewUnavailableError(
			"access_decision_unavailable",
			"the access decision is unavailable",
			err,
		)
	}
	return &responses.CallerAccessResponse{ExternalPaymentReceiveAccessDecision: decision}, nil
}

// resolveCaller returns the first proven caller, or nil when no resolver proves one.
func (u *AuthorizeCallerAccess) resolveCaller(
	credentials *core_interfaces.CallerCredentials,
) (*core_interfaces.ResolvedCaller, error) {
	for _, callerResolver := range u.callerResolvers {
		caller, err := callerResolver.Resolve(credentials)
		if err != nil {
			return nil, err
		}
		if caller != nil {
			return caller, nil
		}
	}
	return nil, nil
}
