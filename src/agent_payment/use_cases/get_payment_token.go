package use_cases

import (
	"context"
	stderrors "errors"

	payment_interfaces "github.com/6022-labs/agentic-agent-node/src/agent_payment/services/interfaces"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/responses"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	runtime_common_settings "github.com/6022-labs/agentic-agent-node/src/runtime_common/settings"
)

// GetPaymentToken reads an ERC-20's metadata so the console can show and scale a rule's prices.
type GetPaymentToken struct {
	evmChainsSettings *runtime_common_settings.EvmChainsSettings
	erc20Requester    payment_interfaces.Erc20RequesterInterface
}

func NewGetPaymentToken(
	evmChainsSettings *runtime_common_settings.EvmChainsSettings,
	erc20Requester payment_interfaces.Erc20RequesterInterface,
) *GetPaymentToken {
	return &GetPaymentToken{evmChainsSettings: evmChainsSettings, erc20Requester: erc20Requester}
}

func (u *GetPaymentToken) Execute(
	ctx context.Context,
	req *requests.GetPaymentTokenRequest,
) (*responses.PaymentTokenResponse, error) {
	if err := req.ValidateAndSanitize(); err != nil {
		return nil, err
	}
	if !u.evmChainsSettings.Has(req.ChainId()) {
		return nil, errors.NewValidationError("network", "node has no RPC for this network")
	}

	token, err := u.erc20Requester.TokenOf(ctx, req.ChainId(), req.Asset)
	if err != nil {
		return nil, u.toAssetError(err)
	}
	return &responses.PaymentTokenResponse{
		Name:                token.Name,
		Symbol:              token.Symbol,
		Decimals:            token.Decimals,
		AssetTransferMethod: token.AssetTransferMethod,
	}, nil
}

// toAssetError keeps an RPC outage a 502; anything else means no usable ERC-20 at the asset.
func (u *GetPaymentToken) toAssetError(err error) error {
	var unavailableErr *errors.UnavailableError
	if stderrors.As(err, &unavailableErr) {
		return err
	}
	var validationErr *errors.ValidationError
	if stderrors.As(err, &validationErr) {
		return errors.NewValidationError("asset", validationErr.Message)
	}
	return errors.NewValidationError("asset", err.Error())
}
