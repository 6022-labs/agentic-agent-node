package requests

// A2AErrorDomain is the ErrorInfo domain of errors the A2A protocol defines.
const A2AErrorDomain = "a2a-protocol.org"

// A2A-specific JSON-RPC error codes (A2A v1.0, JSON-RPC binding).
const (
	A2ATaskNotFound                 = -32001
	A2APushNotificationNotSupported = -32003
	A2AUnsupportedOperation         = -32004
	A2AContentTypeNotSupported      = -32005
	A2AVersionNotSupported          = -32009
)
