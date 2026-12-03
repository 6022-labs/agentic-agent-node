package models

import (
	"time"

	"github.com/6022-labs/agentic-agent-node/src/agent_job/models/enums"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Job is one unit of background work; its lease names the replica running it.
type Job struct {
	Id       string         `gorm:"primaryKey;size:36"`
	Kind     enums.JobKind  `gorm:"not null;size:64;index:idx_jobs_claim,priority:1"`
	State    enums.JobState `gorm:"not null;size:16;index:idx_jobs_claim,priority:2"`
	RunAfter time.Time      `gorm:"not null;index:idx_jobs_claim,priority:3"`
	// Input and Result are the kind handler's own JSON.
	Input  string `gorm:"not null"`
	Result *string
	Error  *string `gorm:"size:1024"`
	// Attempts counts claims, so a job crashing its replica is given up on.
	Attempts        int  `gorm:"not null"`
	CancelRequested bool `gorm:"not null"`
	// LeaseId names one claim, so a replica past its lease cannot touch the next.
	LeaseId    *string `gorm:"size:36"`
	LeaseUntil *time.Time
	FinishedAt *time.Time `gorm:"index:idx_jobs_finished_at"`
	// OwnerId is who the job belongs to and alone may read it; ConversationId groups an owner's jobs.
	OwnerId        *string `gorm:"size:128;index:idx_jobs_owner,priority:1"`
	ConversationId *string `gorm:"size:128;index:idx_jobs_owner,priority:2"`

	CreatedAt time.Time `gorm:"not null;index:idx_jobs_owner,priority:3"`
	UpdatedAt time.Time `gorm:"not null"`
}

func (Job) TableName() string {
	return "jobs"
}

func (m *Job) BeforeCreate(_ *gorm.DB) error {
	now := time.Now()
	if m.Id == "" {
		m.Id = uuid.NewString()
	}
	if m.State == "" {
		m.State = enums.JobStateSubmitted
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = now
	}
	if m.UpdatedAt.IsZero() {
		m.UpdatedAt = now
	}
	return nil
}
