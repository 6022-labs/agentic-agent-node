package a2a

// ErrorDomain is the ErrorInfo domain of errors the A2A protocol defines.
const ErrorDomain = "a2a-protocol.org"

// A2A-specific JSON-RPC error codes (A2A v1.0, JSON-RPC binding).
const (
	TaskNotFound                 = -32001
	TaskNotCancelable            = -32002
	PushNotificationNotSupported = -32003
	UnsupportedOperation         = -32004
	ContentTypeNotSupported      = -32005
	VersionNotSupported          = -32009
)
