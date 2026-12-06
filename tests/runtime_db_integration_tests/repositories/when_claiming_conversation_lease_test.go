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
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
)

type WhenClaimingConversationLeaseTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.ConversationRepository
}

func WhenClaimingConversationLeaseBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenClaimingConversationLeaseTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenClaimingConversationLeaseTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewConversationRepository(dbClient),
	}
}

func WhenClaimingConversationLeaseAfterEach(suite *WhenClaimingConversationLeaseTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenClaimingConversationLeaseTestingSuite) seedConversation(t *testing.T) {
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
func (s *WhenClaimingConversationLeaseTestingSuite) setLease(t *testing.T, leaseId string, until time.Time) {
	t.Helper()
	err := s.dbClient.GetDB(context.Background()).
		Model(&models.Conversation{}).
		Where("id = ?", "c1").
		UpdateColumns(map[string]any{"lease_id": leaseId, "lease_until": until.UTC().Truncate(time.Second)}).
		Error
	assert.NoError(t, err)
}

func (s *WhenClaimingConversationLeaseTestingSuite) stored(t *testing.T) *models.Conversation {
	t.Helper()
	conversation, err := s.sut.GetById(context.Background(), "c1")
	assert.NoError(t, err)
	return conversation
}

func TestWhenClaimingConversationLease(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a free conversation", func(t *testing.T) {
				t.Parallel()

				t.Run("Should lease it without moving updated_at", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingConversationLeaseBeforeEach(tc)
					defer WhenClaimingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)
					before := suite.stored(t)

					claimed, err := suite.sut.ClaimLease(context.Background(), "c1", "turn-a", time.Minute)

					assert.NoError(t, err)
					assert.True(t, claimed)
					after := suite.stored(t)
					if assert.NotNil(t, after) && assert.NotNil(t, after.LeaseId) &&
						assert.NotNil(t, after.LeaseUntil) {
						assert.Equal(t, "turn-a", *after.LeaseId)
						assert.WithinDuration(t, time.Now().Add(time.Minute), *after.LeaseUntil, 5*time.Second)
						assert.True(t, before.UpdatedAt.Equal(after.UpdatedAt))
					}
				})
			})

			t.Run("Given a conversation another turn holds", func(t *testing.T) {
				t.Parallel()

				t.Run("Should refuse it and keep the other lease", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingConversationLeaseBeforeEach(tc)
					defer WhenClaimingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)
					suite.setLease(t, "turn-a", time.Now().Add(time.Minute))

					claimed, err := suite.sut.ClaimLease(context.Background(), "c1", "turn-b", time.Minute)

					assert.NoError(t, err)
					assert.False(t, claimed)
					if after := suite.stored(t); assert.NotNil(t, after) && assert.NotNil(t, after.LeaseId) {
						assert.Equal(t, "turn-a", *after.LeaseId)
					}
				})
			})

			t.Run("Given a lease whose lease expired", func(t *testing.T) {
				t.Parallel()

				t.Run("Should let another turn take it", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingConversationLeaseBeforeEach(tc)
					defer WhenClaimingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)
					suite.setLease(t, "turn-a", time.Now().Add(-time.Minute))

					claimed, err := suite.sut.ClaimLease(context.Background(), "c1", "turn-b", time.Minute)

					assert.NoError(t, err)
					assert.True(t, claimed)
				})
			})

			t.Run("Given an unknown conversation", func(t *testing.T) {
				t.Parallel()

				t.Run("Should report it not claimed", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingConversationLeaseBeforeEach(tc)
					defer WhenClaimingConversationLeaseAfterEach(suite)

					claimed, err := suite.sut.ClaimLease(context.Background(), "missing", "turn-a", time.Minute)

					assert.NoError(t, err)
					assert.False(t, claimed)
				})
			})

			t.Run("Given a held conversation renamed mid-turn", func(t *testing.T) {
				t.Parallel()

				t.Run("Should keep the lease through the update", func(t *testing.T) {
					t.Parallel()
					suite := WhenClaimingConversationLeaseBeforeEach(tc)
					defer WhenClaimingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)
					loaded := suite.stored(t)
					claimed, err := suite.sut.ClaimLease(context.Background(), "c1", "turn-a", time.Minute)
					assert.NoError(t, err)
					assert.True(t, claimed)
					loaded.Name = lo.ToPtr("Renamed")

					_, err = suite.sut.Update(context.Background(), loaded)

					assert.NoError(t, err)
					if after := suite.stored(t); assert.NotNil(t, after) && assert.NotNil(t, after.LeaseId) {
						assert.Equal(t, "Renamed", *after.Name)
						assert.Equal(t, "turn-a", *after.LeaseId)
					}
				})
			})
		})
	}
}
