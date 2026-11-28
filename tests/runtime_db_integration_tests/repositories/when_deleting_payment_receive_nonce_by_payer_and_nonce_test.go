package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/stretchr/testify/assert"
)

type WhenDeletingPaymentReceiveNonceByPayerAndNonceTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.PaymentReceiveNonceRepository
}

func WhenDeletingPaymentReceiveNonceByPayerAndNonceBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenDeletingPaymentReceiveNonceByPayerAndNonceTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenDeletingPaymentReceiveNonceByPayerAndNonceTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewPaymentReceiveNonceRepository(dbClient),
	}
}

func WhenDeletingPaymentReceiveNonceByPayerAndNonceAfterEach(
	suite *WhenDeletingPaymentReceiveNonceByPayerAndNonceTestingSuite,
) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenDeletingPaymentReceiveNonceByPayerAndNonceTestingSuite) countNonces() int64 {
	var count int64
	s.dbClient.GetDB(context.Background()).Model(&models.PaymentReceiveNonce{}).Count(&count)
	return count
}

func TestWhenDeletingPaymentReceiveNonceByPayerAndNonce(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given the payer claimed two nonces", func(t *testing.T) {
				t.Parallel()

				t.Run("Should delete only the one named", func(t *testing.T) {
					t.Parallel()
					suite := WhenDeletingPaymentReceiveNonceByPayerAndNonceBeforeEach(tc)
					defer WhenDeletingPaymentReceiveNonceByPayerAndNonceAfterEach(suite)

					released := newPaymentReceiveNonce("171", time.Now().Add(time.Minute))
					kept := *released
					kept.Nonce = "172"
					for _, nonce := range []*models.PaymentReceiveNonce{released, &kept} {
						_, err := suite.sut.Claim(context.Background(), nonce)
						assert.NoError(t, err)
					}

					err := suite.sut.DeleteByPayerAndNonce(context.Background(), released.Payer, released.Nonce)

					assert.NoError(t, err)
					assert.Equal(t, int64(1), suite.countNonces())
					claimed, err := suite.sut.Claim(context.Background(), released)
					assert.NoError(t, err)
					assert.True(t, claimed)
				})
			})

			t.Run("Given the nonce was never claimed", func(t *testing.T) {
				t.Parallel()

				t.Run("Should be a no-op", func(t *testing.T) {
					t.Parallel()
					suite := WhenDeletingPaymentReceiveNonceByPayerAndNonceBeforeEach(tc)
					defer WhenDeletingPaymentReceiveNonceByPayerAndNonceAfterEach(suite)

					err := suite.sut.DeleteByPayerAndNonce(
						context.Background(),
						common_tests.RandomEthAddress().Hex(),
						"171",
					)

					assert.NoError(t, err)
				})
			})
		})
	}
}
