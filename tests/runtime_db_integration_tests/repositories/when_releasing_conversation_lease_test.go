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

type WhenReleasingConversationLeaseTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.ConversationRepository
}

func WhenReleasingConversationLeaseBeforeEach(
	tc *common_tests.DatabaseTestCase,
) *WhenReleasingConversationLeaseTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenReleasingConversationLeaseTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewConversationRepository(dbClient),
	}
}

func WhenReleasingConversationLeaseAfterEach(suite *WhenReleasingConversationLeaseTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func (s *WhenReleasingConversationLeaseTestingSuite) seedConversation(t *testing.T) {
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
func (s *WhenReleasingConversationLeaseTestingSuite) setLease(t *testing.T, leaseId string, until time.Time) {
	t.Helper()
	err := s.dbClient.GetDB(context.Background()).
		Model(&models.Conversation{}).
		Where("id = ?", "c1").
		UpdateColumns(map[string]any{"lease_id": leaseId, "lease_until": until.UTC().Truncate(time.Second)}).
		Error
	assert.NoError(t, err)
}

func (s *WhenReleasingConversationLeaseTestingSuite) stored(t *testing.T) *models.Conversation {
	t.Helper()
	conversation, err := s.sut.GetById(context.Background(), "c1")
	assert.NoError(t, err)
	return conversation
}

func TestWhenReleasingConversationLease(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given a conversation its own turn holds", func(t *testing.T) {
				t.Parallel()

				t.Run("Should free it for the next turn", func(t *testing.T) {
					t.Parallel()
					suite := WhenReleasingConversationLeaseBeforeEach(tc)
					defer WhenReleasingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)
					suite.setLease(t, "turn-a", time.Now().Add(time.Minute))

					err := suite.sut.ReleaseLease(context.Background(), "c1", "turn-a")

					assert.NoError(t, err)
					if after := suite.stored(t); assert.NotNil(t, after) {
						assert.Nil(t, after.LeaseId)
						assert.Nil(t, after.LeaseUntil)
					}
					claimed, err := suite.sut.ClaimLease(context.Background(), "c1", "turn-b", time.Minute)
					assert.NoError(t, err)
					assert.True(t, claimed)
				})
			})

			t.Run("Given a conversation another turn took over", func(t *testing.T) {
				t.Parallel()

				t.Run("Should leave the other lease in place", func(t *testing.T) {
					t.Parallel()
					suite := WhenReleasingConversationLeaseBeforeEach(tc)
					defer WhenReleasingConversationLeaseAfterEach(suite)
					suite.seedConversation(t)
					suite.setLease(t, "turn-b", time.Now().Add(time.Minute))

					err := suite.sut.ReleaseLease(context.Background(), "c1", "turn-a")

					assert.NoError(t, err)
					if after := suite.stored(t); assert.NotNil(t, after) && assert.NotNil(t, after.LeaseId) {
						assert.Equal(t, "turn-b", *after.LeaseId)
					}
				})
			})
		})
	}
}
