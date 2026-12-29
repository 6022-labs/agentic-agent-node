package requests

import (
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
)

// CreateAccessGrantRequest grants a wallet, named by its address, or a new API key.
type CreateAccessGrantRequest struct {
	AccessGrantFieldsRequest
	Kind    enums.AccessGrantKind `json:"kind"    enums:"wallet,api_key"`
	Address string                `json:"address"`

	// ExpiresAt cannot change later; absent means the access never expires.
	ExpiresAt *time.Time `json:"expiresAt"`
}

func (r *CreateAccessGrantRequest) ValidateAndSanitize() error {
	if err := r.AccessGrantFieldsRequest.ValidateAndSanitize(); err != nil {
		return err
	}
	switch r.Kind {
	case enums.AccessGrantKindWallet:
		r.Address = helpers.NormalizeCallerId(r.Address)
		if !helpers.IsEthAddress(r.Address) {
			return errors.NewValidationError("address", "must be a 0x-prefixed 20-byte hex address")
		}
	case enums.AccessGrantKindApiKey:
		if r.Address != "" {
			return errors.NewValidationError("address", "an API key has no address")
		}
	default:
		return errors.NewValidationError("kind", "must be wallet or api_key")
	}
	if r.ExpiresAt != nil && !r.ExpiresAt.After(time.Now()) {
		return errors.NewValidationError("expiresAt", "must be in the future")
	}
	return nil
}
