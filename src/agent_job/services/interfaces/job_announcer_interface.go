package interfaces

// JobAnnouncerInterface tells this replica's daemon that a job may be due, so it need not wait for its next poll.
type JobAnnouncerInterface interface {
	// Announce never blocks; announcements not heard yet merge into one.
	Announce()
	// Announced receives once per merged announcement.
	Announced() <-chan struct{}
}
