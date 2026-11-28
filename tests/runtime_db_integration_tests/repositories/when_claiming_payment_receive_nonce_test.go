package repositories_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_payment/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/stretchr/testify/assert"
)

type WhenClaimingPaymentReceiveNonceTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.PaymentReceiveNonceRepository
}

func WhenClaimingPaymentReceiveNonceBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenClaimingPaymentReceiveNonceTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenClaimingPaymentReceiveNonceTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewPaymentReceiveNonceRepository(dbClient),
	}
}

func WhenClaimingPaymentReceiveNonceAfterEach(suite *WhenClaimingPaymentReceiveNonceTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenClaimingPaymentReceiveNonceTestingSuite) countNonces() int64 {
	var count int64
	s.dbClient.GetDB(context.Background()).Model(&models.PaymentReceiveNonce{}).Count(&count)
	return count
}

// newPaymentReceiveNonce keeps sub-second precision in a non-UTC zone: the repository must normalize both.
func newPaymentReceiveNonce(nonce string, expiresAt time.Time) *models.PaymentReceiveNonce {
	return &models.PaymentReceiveNonce{
		Payer:     strings.ToLower(common_tests.RandomEthAddress().Hex()),
		Nonce:     nonce,
		ExpiresAt: expiresAt.In(time.FixedZone("UTC+5", 5*3600)),
	}
}

func TestWhenClaimingPaymentReceiveNonce(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a nonce nobody claimed", func(t *testing.T) {
				t.Parallel()

				t.Run("Should claim it", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingPaymentReceiveNonceBeforeEach(tc)
					defer WhenClaimingPaymentReceiveNonceAfterEach(suite)

					claimed, err := suite.sut.Claim(
						context.Background(),
						newPaymentReceiveNonce("171", time.Now().Add(time.Minute)),
					)

					assert.NoError(t, err)
					assert.True(t, claimed)
					assert.Equal(t, int64(1), suite.countNonces())
				})
			})

			t.Run("Given the payer already claimed the nonce", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it unclaimed without an error", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingPaymentReceiveNonceBeforeEach(tc)
					defer WhenClaimingPaymentReceiveNonceAfterEach(suite)

					nonce := newPaymentReceiveNonce("171", time.Now().Add(time.Minute))
					_, err := suite.sut.Claim(context.Background(), nonce)
					assert.NoError(t, err)

					replay := *nonce
					claimed, err := suite.sut.Claim(context.Background(), &replay)

					assert.NoError(t, err)
					assert.False(t, claimed)
					assert.Equal(t, int64(1), suite.countNonces())
				})
			})

			t.Run("Given another payer claimed the same nonce", func(t *testing.T) {
				t.Parallel()

				t.Run("Should claim it for this payer too", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingPaymentReceiveNonceBeforeEach(tc)
					defer WhenClaimingPaymentReceiveNonceAfterEach(suite)

					_, err := suite.sut.Claim(
						context.Background(),
						newPaymentReceiveNonce("171", time.Now().Add(time.Minute)),
					)
					assert.NoError(t, err)

					claimed, err := suite.sut.Claim(
						context.Background(),
						newPaymentReceiveNonce("171", time.Now().Add(time.Minute)),
					)

					assert.NoError(t, err)
					assert.True(t, claimed)
					assert.Equal(t, int64(2), suite.countNonces())
				})
			})
		})
	}
}
