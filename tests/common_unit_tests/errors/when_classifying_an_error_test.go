package errors_test

import (
	"errors"
	"net/http"
	"testing"

	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	"github.com/stretchr/testify/assert"
)

var errCause = errors.New("dial tcp 127.0.0.1:5400: connection refused")

func TestWhenClassifyingAnError(t *testing.T) {
	t.Parallel()

	t.Run("Given a ValidationError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as 400", func(t *testing.T) {
			t.Parallel()

			sourceErr := apperrors.NewValidationError("name", "required")

			classified := apperrors.NewClassifiedError(sourceErr)

			assert.Equal(t, http.StatusBadRequest, classified.Status)
			assert.Equal(t, "", classified.Code)
			assert.Equal(t, sourceErr, classified.Body)
			assert.NoError(t, classified.Cause)
			assert.False(t, classified.Failed())
		})
	})

	t.Run("Given a BadRequestError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as 400", func(t *testing.T) {
			t.Parallel()

			sourceErr := apperrors.NewBadRequestError("invalid_body", "bad body")

			classified := apperrors.NewClassifiedError(sourceErr)

			assert.Equal(t, http.StatusBadRequest, classified.Status)
			assert.Equal(t, "invalid_body", classified.Code)
			assert.Equal(t, sourceErr, classified.Body)
			assert.NoError(t, classified.Cause)
			assert.False(t, classified.Failed())
		})
	})

	t.Run("Given an UnauthorizedError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as 401", func(t *testing.T) {
			t.Parallel()

			sourceErr := apperrors.NewUnauthorizedError("invalid_token", "bad token")

			classified := apperrors.NewClassifiedError(sourceErr)

			assert.Equal(t, http.StatusUnauthorized, classified.Status)
			assert.Equal(t, "invalid_token", classified.Code)
			assert.Equal(t, sourceErr, classified.Body)
			assert.NoError(t, classified.Cause)
			assert.False(t, classified.Failed())
		})
	})

	t.Run("Given a ForbiddenError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as 403", func(t *testing.T) {
			t.Parallel()

			sourceErr := apperrors.NewForbiddenError("permission_denied", "no access")

			classified := apperrors.NewClassifiedError(sourceErr)

			assert.Equal(t, http.StatusForbidden, classified.Status)
			assert.Equal(t, "permission_denied", classified.Code)
			assert.Equal(t, sourceErr, classified.Body)
			assert.NoError(t, classified.Cause)
			assert.False(t, classified.Failed())
		})
	})

	t.Run("Given a PaymentRequiredError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as 402 with its cause", func(t *testing.T) {
			t.Parallel()

			sourceErr := apperrors.NewPaymentRequiredError("settlement_failed", "not settled", errCause)

			classified := apperrors.NewClassifiedError(sourceErr)

			assert.Equal(t, http.StatusPaymentRequired, classified.Status)
			assert.Equal(t, "settlement_failed", classified.Code)
			assert.Equal(t, sourceErr, classified.Body)
			assert.Equal(t, errCause, classified.Cause)
			assert.False(t, classified.Failed())
		})
	})

	t.Run("Given a NotFoundError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as 404", func(t *testing.T) {
			t.Parallel()

			sourceErr := apperrors.NewNotFoundError("draft_not_found", "no draft")

			classified := apperrors.NewClassifiedError(sourceErr)

			assert.Equal(t, http.StatusNotFound, classified.Status)
			assert.Equal(t, "draft_not_found", classified.Code)
			assert.Equal(t, sourceErr, classified.Body)
			assert.NoError(t, classified.Cause)
			assert.False(t, classified.Failed())
		})
	})

	t.Run("Given a ConflictError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as 409", func(t *testing.T) {
			t.Parallel()

			sourceErr := apperrors.NewConflictError("agent_not_minted", "not minted")

			classified := apperrors.NewClassifiedError(sourceErr)

			assert.Equal(t, http.StatusConflict, classified.Status)
			assert.Equal(t, "agent_not_minted", classified.Code)
			assert.Equal(t, sourceErr, classified.Body)
			assert.NoError(t, classified.Cause)
			assert.False(t, classified.Failed())
		})
	})

	t.Run("Given an UnavailableError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as 502 with its cause", func(t *testing.T) {
			t.Parallel()

			sourceErr := apperrors.NewUnavailableError("runtime_unavailable", "unreachable", errCause)

			classified := apperrors.NewClassifiedError(sourceErr)

			assert.Equal(t, http.StatusBadGateway, classified.Status)
			assert.Equal(t, "runtime_unavailable", classified.Code)
			assert.Equal(t, sourceErr, classified.Body)
			assert.Equal(t, errCause, classified.Cause)
			assert.True(t, classified.Failed())
		})
	})

	t.Run("Given an InternalError", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as 500 with its cause", func(t *testing.T) {
			t.Parallel()

			sourceErr := apperrors.NewInternalError("verify_failed", errCause)

			classified := apperrors.NewClassifiedError(sourceErr)

			assert.Equal(t, http.StatusInternalServerError, classified.Status)
			assert.Equal(t, "verify_failed", classified.Code)
			assert.Equal(t, sourceErr, classified.Body)
			assert.Equal(t, errCause, classified.Cause)
			assert.True(t, classified.Failed())
		})
	})

	t.Run("Given a plain error", func(t *testing.T) {
		t.Parallel()

		t.Run("Should classify it as an internal error with its cause", func(t *testing.T) {
			t.Parallel()

			classified := apperrors.NewClassifiedError(errCause)

			assert.Equal(t, http.StatusInternalServerError, classified.Status)
			assert.Equal(t, "internal_error", classified.Code)
			assert.Equal(t, apperrors.NewInternalError("internal_error", errCause), classified.Body)
			assert.Equal(t, errCause, classified.Cause)
			assert.True(t, classified.Failed())
		})
	})
}
