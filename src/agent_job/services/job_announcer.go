package services

// JobAnnouncer is in-process: other replicas only find the job on their own polls.
type JobAnnouncer struct {
	announced chan struct{}
}

func NewJobAnnouncer() *JobAnnouncer {
	return &JobAnnouncer{announced: make(chan struct{}, 1)}
}

func (a *JobAnnouncer) Announce() {
	select {
	case a.announced <- struct{}{}:
	default:
	}
}

func (a *JobAnnouncer) Announced() <-chan struct{} {
	return a.announced
}
