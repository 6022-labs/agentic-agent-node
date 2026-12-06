package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models"
	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	job_repositories "github.com/6022-labs/agentic-agent-node/src/agent_job/repositories"
	knowledge_enums "github.com/6022-labs/agentic-agent-node/src/agent_knowledge/models/enums"
	"github.com/6022-labs/agentic-agent-node/src/runtime_db"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// claimCandidates bounds the due jobs one claim tries, as other replicas may win them.
	claimCandidates = 5
	// handBackTimeout bounds handing back a claim of unknown outcome.
	handBackTimeout = 5 * time.Second
)

// JobRepository leases with a conditional update: sqlite and mysql lack SKIP LOCKED and RETURNING.
type JobRepository struct {
	client *runtime_db.DatabaseClient
}

func NewJobRepository(client *runtime_db.DatabaseClient) *JobRepository {
	return &JobRepository{client: client}
}

func (r *JobRepository) Create(ctx context.Context, job *models.Job) error {
	// Normalized here: a sub-second RunAfter would only be due a second later.
	if job.RunAfter.IsZero() {
		job.RunAfter = time.Now()
	}
	job.RunAfter = r.normalize(job.RunAfter)
	return r.client.GetDB(ctx).Create(job).Error
}

func (r *JobRepository) CreateOnce(ctx context.Context, job *models.Job) (*models.Job, bool, error) {
	if job.RunAfter.IsZero() {
		job.RunAfter = time.Now()
	}
	job.RunAfter = r.normalize(job.RunAfter)
	// Owner queries sort on updated_at: it must match later updates' zone and precision.
	job.CreatedAt = r.now()
	job.UpdatedAt = job.CreatedAt
	result := r.client.GetDB(ctx).Clauses(r.skipDuplicate()).Create(job)
	if result.Error != nil {
		return nil, false, result.Error
	}
	if result.RowsAffected == 1 {
		return job, true, nil
	}

	var existing models.Job
	if err := r.client.GetDB(ctx).First(&existing, "id = ?", job.Id).Error; err != nil {
		return nil, false, err
	}
	return &existing, false, nil
}

func (r *JobRepository) GetById(ctx context.Context, id string) (*models.Job, error) {
	var entity models.Job
	err := r.client.GetDB(ctx).First(&entity, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *JobRepository) GetByOwner(ctx context.Context, id string, ownerId string) (*models.Job, error) {
	var entity models.Job
	err := r.client.GetDB(ctx).First(&entity, "id = ? AND owner_id = ?", id, ownerId).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *JobRepository) ListByOwner(
	ctx context.Context,
	filter *job_repositories.JobOwnerFilter,
	offset int,
	limit int,
) ([]models.Job, error) {
	var jobs []models.Job
	err := r.byOwner(ctx, filter).
		Order("updated_at DESC").
		Order("id DESC").
		Offset(offset).
		Limit(limit).
		Find(&jobs).
		Error
	return jobs, err
}

func (r *JobRepository) CountByOwner(ctx context.Context, filter *job_repositories.JobOwnerFilter) (int64, error) {
	var count int64
	err := r.byOwner(ctx, filter).Count(&count).Error
	return count, err
}

func (r *JobRepository) ClaimNext(
	ctx context.Context,
	kinds []enums.JobKind,
	leaseDuration time.Duration,
) (*models.Job, error) {
	now := r.now()

	var candidates []string
	err := r.claimable(ctx, now).
		Where("kind IN ?", kinds).
		Order("run_after ASC").
		Limit(claimCandidates).
		Pluck("id", &candidates).
		Error
	if err != nil {
		return nil, err
	}

	for _, id := range candidates {
		leaseId := uuid.NewString()
		result := r.claimable(ctx, now).
			Where("id = ?", id).
			Updates(map[string]any{
				"state":       enums.JobStateWorking,
				"lease_id":    leaseId,
				"lease_until": now.Add(leaseDuration),
				"attempts":    gorm.Expr("attempts + 1"),
				"updated_at":  now,
			})
		if result.Error != nil {
			// The update may have committed anyway; handing back is a no-op otherwise.
			r.handBack(ctx, id, leaseId)
			return nil, result.Error
		}
		if result.RowsAffected == 1 {
			return r.readClaimed(ctx, id, leaseId)
		}
	}
	return nil, nil
}

func (r *JobRepository) RenewLease(
	ctx context.Context,
	job *models.Job,
	leaseDuration time.Duration,
) (*models.Job, error) {
	now := r.now()
	// UpdateColumns keeps updated_at, A2A's status time: a renewal is no status change.
	err := r.leased(ctx, job).UpdateColumns(map[string]any{"lease_until": now.Add(leaseDuration)}).Error
	if err != nil {
		return nil, err
	}
	// Read back: mysql reports an unchanged row as unaffected.
	return r.held(ctx, job.Id, *job.LeaseId)
}

func (r *JobRepository) Finish(ctx context.Context, job *models.Job) (bool, error) {
	now := r.now()
	result := r.leased(ctx, job).Updates(map[string]any{
		"state":       job.State,
		"result":      job.Result,
		"error":       job.Error,
		"lease_id":    nil,
		"lease_until": nil,
		"finished_at": now,
		"updated_at":  now,
	})
	return result.RowsAffected == 1, result.Error
}

func (r *JobRepository) Requeue(ctx context.Context, job *models.Job) (bool, error) {
	result := r.leased(ctx, job).Updates(map[string]any{
		"state":       enums.JobStateSubmitted,
		"lease_id":    nil,
		"lease_until": nil,
		"attempts":    gorm.Expr("attempts - 1"),
		"updated_at":  r.now(),
	})
	return result.RowsAffected == 1, result.Error
}

func (r *JobRepository) RequestCancel(ctx context.Context, id string) (bool, error) {
	now := r.now()
	err := r.client.GetDB(ctx).
		Model(&models.Job{}).
		Where("id = ? AND state = ? AND lease_id IS NULL", id, enums.JobStateSubmitted).
		Updates(map[string]any{"state": enums.JobStateCanceled, "finished_at": now, "updated_at": now}).
		Error
	if err != nil {
		return false, err
	}
	// The flag survives a claim or requeue landing between the two updates.
	err = r.client.GetDB(ctx).
		Model(&models.Job{}).
		Where("id = ? AND state IN ?", id, []enums.JobState{enums.JobStateSubmitted, enums.JobStateWorking}).
		// A flag is no status change: updated_at stays.
		UpdateColumns(map[string]any{"cancel_requested": true}).
		Error
	if err != nil {
		return false, err
	}

	job, err := r.GetById(ctx, id)
	if err != nil || job == nil {
		return false, err
	}
	return job.State == enums.JobStateCanceled || (!r.isFinished(job) && job.CancelRequested), nil
}

func (r *JobRepository) DeleteFinishedBefore(ctx context.Context, cutoff time.Time) error {
	return r.client.GetDB(ctx).Delete(&models.Job{}, "finished_at < ?", r.normalize(cutoff)).Error
}

func (r *JobRepository) isFinished(job *models.Job) bool {
	return job.State == enums.JobStateCompleted ||
		job.State == enums.JobStateFailed ||
		job.State == enums.JobStateCanceled
}

func (r *JobRepository) byOwner(ctx context.Context, filter *job_repositories.JobOwnerFilter) *gorm.DB {
	query := r.client.GetDB(ctx).
		Model(&models.Job{}).
		Where("kind = ? AND owner_id = ?", filter.Kind, filter.OwnerId)
	if filter.ConversationId != nil {
		query = query.Where("conversation_id = ?", *filter.ConversationId)
	}
	if filter.State != nil {
		query = query.Where("state = ?", *filter.State)
	}
	if filter.UpdatedAfter != nil {
		query = query.Where("updated_at >= ?", r.normalize(*filter.UpdatedAfter))
	}
	return query
}

// skipDuplicate makes a duplicate insert affect no row: MySQL's ON DUPLICATE KEY would count one under clientFoundRows.
func (r *JobRepository) skipDuplicate() clause.Expression {
	switch r.client.GetDriver() {
	case knowledge_enums.DatabaseDriverMySQL, knowledge_enums.DatabaseDriverMariaDB:
		return clause.Insert{Modifier: "IGNORE"}
	default:
		return clause.OnConflict{Columns: []clause.Column{{Name: "id"}}, DoNothing: true}
	}
}

// claimable matches due jobs nobody holds, including those whose lease expired.
func (r *JobRepository) claimable(ctx context.Context, now time.Time) *gorm.DB {
	return r.client.GetDB(ctx).
		Model(&models.Job{}).
		Where("state IN ?", []enums.JobState{enums.JobStateSubmitted, enums.JobStateWorking}).
		Where("run_after <= ?", now).
		Where("lease_until IS NULL OR lease_until < ?", now)
}

func (r *JobRepository) leased(ctx context.Context, job *models.Job) *gorm.DB {
	return r.client.GetDB(ctx).
		Model(&models.Job{}).
		Where("id = ? AND lease_id = ?", job.Id, job.LeaseId)
}

// readClaimed hands the lease back when the read fails, so the claim costs no attempt.
func (r *JobRepository) readClaimed(ctx context.Context, id string, leaseId string) (*models.Job, error) {
	job, err := r.held(ctx, id, leaseId)
	if err == nil {
		return job, nil
	}
	r.handBack(ctx, id, leaseId)
	return nil, err
}

// handBack uses its own deadline: ctx may be the one that just expired.
func (r *JobRepository) handBack(ctx context.Context, id string, leaseId string) {
	handBackCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), handBackTimeout)
	defer cancel()
	_, _ = r.Requeue(handBackCtx, &models.Job{Id: id, LeaseId: &leaseId})
}

// held returns nil when another claim replaced leaseId.
func (r *JobRepository) held(ctx context.Context, id string, leaseId string) (*models.Job, error) {
	job, err := r.GetById(ctx, id)
	if err != nil || job == nil || job.LeaseId == nil || *job.LeaseId != leaseId {
		return nil, err
	}
	return job, nil
}

func (r *JobRepository) now() time.Time {
	return r.normalize(time.Now())
}

// normalize keeps one zone and whole seconds: sqlite compares datetimes as text.
func (r *JobRepository) normalize(t time.Time) time.Time {
	return t.UTC().Truncate(time.Second)
}
