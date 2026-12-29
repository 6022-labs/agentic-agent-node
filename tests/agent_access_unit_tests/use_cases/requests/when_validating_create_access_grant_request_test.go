package requests_test

import (
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_access/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/agent_access/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func TestWhenValidatingCreateAccessGrantRequest(t *testing.T) {
	t.Parallel()

	address := common_tests.RandomEthAddress().Hex()
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)
	generateRequest := func(kind enums.AccessGrantKind, address string) *requests.CreateAccessGrantRequest {
		return &requests.CreateAccessGrantRequest{
			AccessGrantFieldsRequest: requests.AccessGrantFieldsRequest{
				Name:        " Ops ",
				Permissions: access.Permissions{access.ScopeLlm: access.LevelWrite},
			},
			Kind:    kind,
			Address: address,
		}
	}

	t.Run("Given a blank name", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the name field", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindWallet, address)
			request.Name = "  "

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "name", appErr.Field)
		})
	})

	t.Run("Given a name longer than 64 characters", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the name field", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindWallet, address)
			request.Name = strings.Repeat("a", 65)

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "name", appErr.Field)
		})
	})

	t.Run("Given no permission", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the permissions field", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindWallet, address)
			request.Permissions = nil

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "permissions", appErr.Field)
		})
	})

	t.Run("Given an unknown scope", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the permissions field", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindWallet, address)
			request.Permissions = access.Permissions{"billing": access.LevelRead}

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "permissions", appErr.Field)
		})
	})

	t.Run("Given an unknown level", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the permissions field", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindWallet, address)
			request.Permissions = access.Permissions{access.ScopeLlm: "admin"}

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "permissions", appErr.Field)
		})
	})

	t.Run("Given an expiry in the past", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the expiresAt field", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindApiKey, "")
			request.ExpiresAt = &past

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "expiresAt", appErr.Field)
		})
	})

	t.Run("Given a system role as kind", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the kind field", func(t *testing.T) {
			t.Parallel()

			request := generateRequest("owner", address)

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "kind", appErr.Field)
		})
	})

	t.Run("Given a malformed address", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the address field", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindWallet, "0x123")

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "address", appErr.Field)
		})
	})

	t.Run("Given a wallet with an expiry in the future", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindWallet, address)
			request.ExpiresAt = &future

			assert.NoError(t, request.ValidateAndSanitize())
		})
	})

	t.Run("Given an address on an API key", func(t *testing.T) {
		t.Parallel()

		t.Run("Should reject it on the address field", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindApiKey, address)

			err := request.ValidateAndSanitize()

			var appErr *apperrors.ValidationError
			assert.ErrorAs(t, err, &appErr)
			assert.Equal(t, "address", appErr.Field)
		})
	})

	t.Run("Given a valid wallet request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should trim the name and lowercase the address", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindWallet, address)

			assert.NoError(t, request.ValidateAndSanitize())
			assert.Equal(t, "Ops", request.Name)
			assert.Equal(t, strings.ToLower(address), request.Address)
		})
	})

	t.Run("Given a valid API key request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should accept it", func(t *testing.T) {
			t.Parallel()

			request := generateRequest(enums.AccessGrantKindApiKey, "")
			request.ExpiresAt = &future

			assert.NoError(t, request.ValidateAndSanitize())
		})
	})
}
