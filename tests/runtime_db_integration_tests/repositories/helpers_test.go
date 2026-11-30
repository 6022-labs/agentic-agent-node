package repositories_test

import (
	"context"
	"strings"
	"testing"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"

	job_models "github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db/settings"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/container_builders"
	"github.com/6022-labs/agentic-agent-node/tests/common_tests/model_builders"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

// newMigratedDatabase creates a fresh migrated database and returns its builder and name for teardown plus its client.
func newMigratedDatabase(
	tc *common_tests.DatabaseTestCase,
) (container_builders.DatabaseContainerBuilderInterface, string, *runtime_db.DatabaseClient) {
	databaseContainerBuilder := tc.ClientBuilderFn()
	dbName, connectionString := databaseContainerBuilder.Create()

	migrationFolderPath, err := common_tests.FindRuntimeMigrationFolderPath()
	if err != nil {
		panic(err)
	}

	dbClient, err := runtime_db.NewDatabaseClient(
		&settings.DatabaseSettings{Driver: tc.Driver, Url: connectionString},
		&settings.MigrationsSettings{FolderPath: *migrationFolderPath},
		zap.NewNop(),
	)
	if err != nil {
		panic(err)
	}
	if err := dbClient.Migrate(); err != nil {
		panic(err)
	}

	return databaseContainerBuilder, dbName, dbClient
}

// assertUniqueViolation matches the driver-specific duplicate-key wording of postgres, mysql/mariadb and sqlite.
func assertUniqueViolation(t *testing.T, err error) {
	t.Helper()
	if assert.Error(t, err) {
		msg := strings.ToLower(err.Error())
		assert.True(
			t,
			strings.Contains(msg, "duplicate") || strings.Contains(msg, "unique"),
			"not a unique violation: %v",
			err,
		)
	}
}

func newTestJob(kind enums.JobKind) *job_models.Job {
	return model_builders.NewJobBuilder().WithKind(kind).Build()
}

// setJobColumns stages a row state the repository only reaches over time.
func setJobColumns(t *testing.T, dbClient *runtime_db.DatabaseClient, id string, columns map[string]any) {
	t.Helper()
	err := dbClient.GetDB(context.Background()).Model(&job_models.Job{}).Where("id = ?", id).Updates(columns).Error
	assert.NoError(t, err)
}
