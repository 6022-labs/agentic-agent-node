package use_cases_test

import (
	"context"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases"
	"github.com/6022-labs/agentic-agent-node/src/agent_payment/use_cases/requests"
	apperrors "github.com/6022-labs/agentic-agent-node/src/common/errors"
	payment_repositories_mocks "github.com/6022-labs/agentic-agent-node/tests/agent_payment_mocks/repositories_mocks"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type WhenReleasingPaymentReceiveNonceTestingSuite struct {
	sut *use_cases.ReleasePaymentReceiveNonce

	mockPaymentReceiveNonceRepository *payment_repositories_mocks.MockPaymentReceiveNonceRepositoryInterface
}

func WhenReleasingPaymentReceiveNonceBeforeEach(t *testing.T) *WhenReleasingPaymentReceiveNonceTestingSuite {
	mockController := gomock.NewController(t)

	mockPaymentReceiveNonceRepository := payment_repositories_mocks.NewMockPaymentReceiveNonceRepositoryInterface(
		mockController,
	)

	return &WhenReleasingPaymentReceiveNonceTestingSuite{
		sut:                               use_cases.NewReleasePaymentReceiveNonce(mockPaymentReceiveNonceRepository),
		mockPaymentReceiveNonceRepository: mockPaymentReceiveNonceRepository,
	}
}

func TestWhenReleasingPaymentReceiveNonce(t *testing.T) {
	t.Parallel()

	t.Run("Given an invalid request", func(t *testing.T) {
		t.Parallel()

		t.Run("Should return a validation error without touching dependencies", func(t *testing.T) {
			t.Parallel()

			suite := WhenReleasingPaymentReceiveNonceBeforeEach(t)

			err := suite.sut.Execute(context.Background(), &requests.ReleasePaymentReceiveNonceRequest{})

			var validationError *apperrors.ValidationError
			assert.ErrorAs(t, err, &validationError)
		})
	})

	t.Run("Given deleting the nonce fails", func(t *testing.T) {
		t.Parallel()

		initSuite := func(suite *WhenReleasingPaymentReceiveNonceTestingSuite) {
			suite.mockPaymentReceiveNonceRepository.EXPECT().
				DeleteByPayerAndNonce(gomock.Any(), gomock.Any(), gomock.Any()).
				Return(assert.AnError).
				Times(1)
		}

		t.Run("Should return an InternalError", func(t *testing.T) {
			t.Parallel()

			suite := WhenReleasingPaymentReceiveNonceBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(context.Background(), &requests.ReleasePaymentReceiveNonceRequest{
				Payer: common_tests.RandomEthAddress().Hex(),
				Nonce: "171",
			})

			var internalError *apperrors.InternalError
			assert.ErrorAs(t, err, &internalError)
			assert.Equal(t, "release_payment_receive_nonce_failed", internalError.Code)
		})
	})

	t.Run("Given a claimed nonce", func(t *testing.T) {
		t.Parallel()

		payer := strings.ToLower(common_tests.RandomEthAddress().Hex())

		initSuite := func(suite *WhenReleasingPaymentReceiveNonceTestingSuite) {
			suite.mockPaymentReceiveNonceRepository.EXPECT().
				DeleteByPayerAndNonce(gomock.Any(), payer, "171").
				Return(nil).
				Times(1)
		}

		t.Run("Should delete it", func(t *testing.T) {
			t.Parallel()

			suite := WhenReleasingPaymentReceiveNonceBeforeEach(t)
			initSuite(suite)

			err := suite.sut.Execute(context.Background(), &requests.ReleasePaymentReceiveNonceRequest{
				Payer: payer,
				Nonce: "171",
			})

			assert.NoError(t, err)
		})
	})
}
