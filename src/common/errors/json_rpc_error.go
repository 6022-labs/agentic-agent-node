package errors

import "fmt"

// JSON-RPC 2.0 standard error codes.
const (
	JsonRpcParseError     = -32700
	JsonRpcInvalidRequest = -32600
	JsonRpcMethodNotFound = -32601
	JsonRpcInvalidParams  = -32602
	JsonRpcInternalError  = -32603
)

// JsonRpcError is a protocol error a JSON-RPC endpoint answers as is; Reason and Domain name it in error.data.
type JsonRpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Reason  string `json:"-"`
	Domain  string `json:"-"`
}

func NewJsonRpcError(code int, domain, reason, message string) *JsonRpcError {
	return &JsonRpcError{Code: code, Message: message, Reason: reason, Domain: domain}
}

func (e *JsonRpcError) Error() string {
	return fmt.Sprintf("json-rpc %d %s: %s", e.Code, e.Reason, e.Message)
}
