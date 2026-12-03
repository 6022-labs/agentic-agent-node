package enums

// JobState names follow A2A's task states.
type JobState string

const (
	JobStateSubmitted JobState = "submitted"
	JobStateWorking   JobState = "working"
	JobStateCompleted JobState = "completed"
	JobStateFailed    JobState = "failed"
	JobStateCanceled  JobState = "canceled"
)

func GetAllJobStates() []JobState {
	return []JobState{JobStateSubmitted, JobStateWorking, JobStateCompleted, JobStateFailed, JobStateCanceled}
}
