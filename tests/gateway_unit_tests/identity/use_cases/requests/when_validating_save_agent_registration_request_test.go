package requests_test

import (
	"mime/multipart"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/6022-labs/agentic-agent-node/src/gateway/identity/use_cases/requests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
)

func validSaveAgentRegistrationRequest() *requests.SaveAgentRegistrationRequest {
	return &requests.SaveAgentRegistrationRequest{
		ChainIdRequest:    requests.ChainIdRequest{ChainId: "80002"},
		CollectionAddress: common_tests.RandomEthAddress().Hex(),
		Name:              "claims",
		AttributesRaw:     `{"role":"expert"}`,
		Image:             &multipart.FileHeader{Filename: "avatar.png", Size: 128},
	}
}

func TestWhenValidatingSaveAgentRegistrationRequest(t *testing.T) {
	t.Parallel()

	t.Run("Given a missing image", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on image", func(t *testing.T) {
			t.Parallel()

			request := validSaveAgentRegistrationRequest()
			request.Image = nil

			assert.Equal(t, errors.NewValidationError("image", "is required"), request.ValidateAndSanitize())
		})
	})

	t.Run("Given an empty image", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error on image", func(t *testing.T) {
			t.Parallel()

			request := validSaveAgentRegistrationRequest()
			request.Image.Size = 0

			assert.Equal(t, errors.NewValidationError("image", "is required"), request.ValidateAndSanitize())
		})
	})

	t.Run("Given a valid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return no error", func(t *testing.T) {
			t.Parallel()

			assert.NoError(t, validSaveAgentRegistrationRequest().ValidateAndSanitize())
		})
	})
}
