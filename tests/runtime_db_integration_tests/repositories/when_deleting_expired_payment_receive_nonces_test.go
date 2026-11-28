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

type WhenDeletingExpiredPaymentReceiveNoncesTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.PaymentReceiveNonceRepository
}

func WhenDeletingExpiredPaymentReceiveNoncesBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenDeletingExpiredPaymentReceiveNoncesTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenDeletingExpiredPaymentReceiveNoncesTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewPaymentReceiveNonceRepository(dbClient),
	}
}

func WhenDeletingExpiredPaymentReceiveNoncesAfterEach(suite *WhenDeletingExpiredPaymentReceiveNoncesTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenDeletingExpiredPaymentReceiveNonces(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given an expired nonce and a live one", func(t *testing.T) {
				t.Parallel()

				t.Run("Should delete only the expired one", func(t *testing.T) {
					t.Parallel()
					suite := WhenDeletingExpiredPaymentReceiveNoncesBeforeEach(tc)
					defer WhenDeletingExpiredPaymentReceiveNoncesAfterEach(suite)

					now := time.Now().In(time.FixedZone("UTC-7", -7*3600))
					expired := newPaymentReceiveNonce("171", now.Add(-2*time.Second))
					live := newPaymentReceiveNonce("172", now.Add(2*time.Second))
					for _, nonce := range []*models.PaymentReceiveNonce{expired, live} {
						_, err := suite.sut.Claim(context.Background(), nonce)
						assert.NoError(t, err)
					}

					err := suite.sut.DeleteExpired(context.Background(), now)

					assert.NoError(t, err)
					var remaining []models.PaymentReceiveNonce
					suite.dbClient.GetDB(context.Background()).Find(&remaining)
					if assert.Len(t, remaining, 1) {
						assert.Equal(t, live.Nonce, remaining[0].Nonce)
					}
				})
			})
		})
	}
}
