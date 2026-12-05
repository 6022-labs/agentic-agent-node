package a2a

const (
	// Version is the only A2A protocol version 6022 agents speak.
	Version = "1.0"
	// VersionHeader names the protocol version of a call; the spec also accepts it as a query parameter.
	VersionHeader = "A2A-Version"
)

const (
	RoleUser  = "ROLE_USER"
	RoleAgent = "ROLE_AGENT"
)
