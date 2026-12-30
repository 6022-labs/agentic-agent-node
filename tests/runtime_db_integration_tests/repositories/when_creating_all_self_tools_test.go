package repositories_test

import (
	"context"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_reasoning/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/repositories"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/seeds"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

type WhenCreatingAllSelfToolsTestingSuite struct {
	dbName                   string
	dbClient                 *runtime_db.DatabaseClient
	databaseContainerBuilder container_builders.DatabaseContainerBuilderInterface
	sut                      *repositories.SelfToolRepository
}

func WhenCreatingAllSelfToolsBeforeEach(tc *common_tests.DatabaseTestCase) *WhenCreatingAllSelfToolsTestingSuite {
	databaseContainerBuilder, dbName, dbClient := newMigratedDatabase(tc)

	return &WhenCreatingAllSelfToolsTestingSuite{
		dbName:                   dbName,
		dbClient:                 dbClient,
		databaseContainerBuilder: databaseContainerBuilder,
		sut:                      repositories.NewSelfToolRepository(dbClient),
	}
}

func WhenCreatingAllSelfToolsAfterEach(suite *WhenCreatingAllSelfToolsTestingSuite) {
	_ = suite.dbClient.Close()
	suite.databaseContainerBuilder.DropDatabase(suite.dbName)
}

func TestWhenCreatingAllSelfTools(t *testing.T) {
	t.Parallel()

	for _, tc := range common_tests.DatabaseTestCases() {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			t.Run("Given several valid tools", func(t *testing.T) {
				t.Parallel()

				t.Run("Should persist each one with a generated Id", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingAllSelfToolsBeforeEach(tc)
					defer WhenCreatingAllSelfToolsAfterEach(suite)

					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)

					err := suite.sut.CreateAll(context.Background(), []*models.SelfTool{
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(agentId).
							WithName("bash").
							WithEnabled(true).
							Build(),
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(agentId).
							WithName("curl").
							WithEnabled(false).
							Build(),
					})

					assert.NoError(t, err)
					persisted, err := suite.sut.ListByAgentId(context.Background(), agentId)
					assert.NoError(t, err)
					if assert.Len(t, persisted, 2) {
						assert.NotEqual(t, uuid.Nil, persisted[0].Id)
						assert.NotEqual(t, persisted[0].Id, persisted[1].Id)
						assert.Equal(t, "bash", persisted[0].Name)
						assert.True(t, persisted[0].Enabled)
						assert.Equal(t, "curl", persisted[1].Name)
						assert.False(t, persisted[1].Enabled)
					}
				})
			})

			t.Run("Given the agent already has a tool with one of the names", func(t *testing.T) {
				t.Parallel()

				t.Run("Should reject the duplicate", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingAllSelfToolsBeforeEach(tc)
					defer WhenCreatingAllSelfToolsAfterEach(suite)

					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					seeds.SeedSelfTool(
						suite.dbClient,
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(agentId).
							WithName("bash").
							WithEnabled(true).
							Build(),
					)

					err := suite.sut.CreateAll(context.Background(), []*models.SelfTool{
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(agentId).
							WithName("curl").
							WithEnabled(true).
							Build(),
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(agentId).
							WithName("bash").
							WithEnabled(false).
							Build(),
					})

					assertUniqueViolation(t, err)
				})

				t.Run("Should keep only the original row", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingAllSelfToolsBeforeEach(tc)
					defer WhenCreatingAllSelfToolsAfterEach(suite)

					agentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, agentId)
					seeds.SeedSelfTool(
						suite.dbClient,
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(agentId).
							WithName("bash").
							WithEnabled(true).
							Build(),
					)

					_ = suite.sut.CreateAll(context.Background(), []*models.SelfTool{
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(agentId).
							WithName("curl").
							WithEnabled(true).
							Build(),
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(agentId).
							WithName("bash").
							WithEnabled(false).
							Build(),
					})

					var count int64
					suite.dbClient.GetDB(context.Background()).Model(&models.SelfTool{}).Count(&count)
					assert.Equal(t, int64(1), count)
				})
			})

			t.Run("Given the same name under a different agent", func(t *testing.T) {
				t.Parallel()

				t.Run("Should allow it since uniqueness is scoped per agent", func(t *testing.T) {
					t.Parallel()
					suite := WhenCreatingAllSelfToolsBeforeEach(tc)
					defer WhenCreatingAllSelfToolsAfterEach(suite)

					firstAgentId := uuid.New()
					secondAgentId := uuid.New()
					seeds.SeedAgent(suite.dbClient, firstAgentId)
					seeds.SeedAgent(suite.dbClient, secondAgentId)
					seeds.SeedSelfTool(
						suite.dbClient,
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(firstAgentId).
							WithName("bash").
							WithEnabled(true).
							Build(),
					)

					err := suite.sut.CreateAll(context.Background(), []*models.SelfTool{
						model_builders.NewSelfToolBuilder().
							WithId(uuid.Nil).
							WithAgentId(secondAgentId).
							WithName("bash").
							WithEnabled(true).
							Build(),
					})

					assert.NoError(t, err)

					var count int64
					suite.dbClient.GetDB(context.Background()).Model(&models.SelfTool{}).Count(&count)
					assert.Equal(t, int64(2), count)
				})
			})
		})
	}
}
