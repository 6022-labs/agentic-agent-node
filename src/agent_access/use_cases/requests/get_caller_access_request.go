package requests

import (
	"strings"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/common/helpers"
)

// GetCallerAccessRequest names who is calling: a proven wallet address or a raw API key.
type GetCallerAccessRequest struct {
	Address string `json:"address"`
	ApiKey  string `json:"apiKey"`
}

func (r *GetCallerAccessRequest) ValidateAndSanitize() error {
	r.ApiKey = strings.TrimSpace(r.ApiKey)
	r.Address = helpers.NormalizeCallerId(r.Address)
	if (r.Address == "") == (r.ApiKey == "") {
		return errors.NewValidationError("address", "exactly one of address and apiKey is required")
	}
	if r.Address != "" && !helpers.IsEthAddress(r.Address) {
		return errors.NewValidationError("address", "must be a 0x-prefixed 20-byte hex address")
	}
	return nil
}
