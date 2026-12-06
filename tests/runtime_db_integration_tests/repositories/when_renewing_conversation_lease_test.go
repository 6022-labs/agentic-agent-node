package repositories_test

import (
	"context"
	"testing"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_knowledge/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/seeds"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type WhenRenewingConversationLeaseTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.ConversationRepository
}

func WhenRenewingConversationLeaseBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenRenewingConversationLeaseTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenRenewingConversationLeaseTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewConversationRepository(dbClient),
	}
}

func WhenRenewingConversationLeaseAfterEach(suite *WhenRenewingConversationLeaseTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenRenewingConversationLeaseTestingSuite) seedConversation(t *testing.T) {
	t.Helper()
	agentId := uuid.New()
	seeds.SeedAgent(s.dbClient, agentId)
	_, err := s.sut.Create(context.Background(), model_builders.NewConversationBuilder().
		WithId("c1").
		WithAgentId(agentId).
		Build())
	assert.NoError(t, err)
}

// setLease writes a lease directly, e.g. an expired one.
func (s *WhenRenewingConversationLeaseTestingSuite) setLease(t *testing.T, leaseId string, until time.Time) {
	t.Helper()
	err := s.dbClient.GetDB(context.Background()).
		Model(&models.Conversation{}).
		Where("id = ?", "c1").
		UpdateColumns(map[string]any{"lease_id": leaseId, "lease_until": until.UTC().Truncate(time.Second)}).
		Error
	assert.NoError(t, err)
}

func (s *WhenRenewingConversationLeaseTestingSuite) stored(t *testing.T) *models.Conversation {
	t.Helper()
	conversation, err := s.sut.GetById(context.Background(), "c1")
	assert.NoError(t, err)
	return conversation
}

func TestWhenRenewingConversationLease(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a lease its turn still owns", func(t *testing.T) {
				t.Parallel()

				t.Run("Should extend it by the lease", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingConversationLeaseBeforeEach(tc)
					defer WhenRenewingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)
					suite.setLease(t, "turn-a", time.Now().Add(10*time.Second))

					renewed, err := suite.sut.RenewLease(context.Background(), "c1", "turn-a", time.Hour)

					assert.NoError(t, err)
					assert.True(t, renewed)
					if after := suite.stored(t); assert.NotNil(t, after) && assert.NotNil(t, after.LeaseUntil) {
						assert.WithinDuration(t, time.Now().Add(time.Hour), *after.LeaseUntil, 5*time.Second)
					}
				})

				t.Run("Should report it held when renewed twice within one second", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingConversationLeaseBeforeEach(tc)
					defer WhenRenewingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)
					suite.setLease(t, "turn-a", time.Now().Add(10*time.Second))

					first, err := suite.sut.RenewLease(context.Background(), "c1", "turn-a", time.Minute)
					assert.NoError(t, err)
					second, err := suite.sut.RenewLease(context.Background(), "c1", "turn-a", time.Minute)

					assert.NoError(t, err)
					assert.True(t, first)
					assert.True(t, second)
				})
			})

			t.Run("Given a lease already released", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it lost and leave the conversation free", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingConversationLeaseBeforeEach(tc)
					defer WhenRenewingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)

					renewed, err := suite.sut.RenewLease(context.Background(), "c1", "turn-a", time.Minute)

					assert.NoError(t, err)
					assert.False(t, renewed)
					if after := suite.stored(t); assert.NotNil(t, after) {
						assert.Nil(t, after.LeaseId)
						assert.Nil(t, after.LeaseUntil)
					}
				})
			})

			t.Run("Given a lease another turn took over", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it lost and keep the other lease", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingConversationLeaseBeforeEach(tc)
					defer WhenRenewingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)
					suite.setLease(t, "turn-b", time.Now().Add(time.Minute))

					renewed, err := suite.sut.RenewLease(context.Background(), "c1", "turn-a", time.Hour)

					assert.NoError(t, err)
					assert.False(t, renewed)
					if after := suite.stored(t); assert.NotNil(t, after) && assert.NotNil(t, after.LeaseId) {
						assert.Equal(t, "turn-b", *after.LeaseId)
					}
				})
			})

			t.Run("Given an unknown conversation", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it not renewed", func(t *testing.T) {
					t.Parallel()
					suite := WhenRenewingConversationLeaseBeforeEach(tc)
					defer WhenRenewingConversationLeaseAfterEach(suite)

					renewed, err := suite.sut.RenewLease(context.Background(), "missing", "turn-a", time.Minute)

					assert.NoError(t, err)
					assert.False(t, renewed)
				})
			})
		})
	}
}
