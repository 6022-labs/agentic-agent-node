package mvc

import "encoding/json"

// errorInfoType tags each error.data entry, which A2A requires to carry an @type.
const errorInfoType = "type.googleapis.com/google.rpc.ErrorInfo"

// JsonRpcErrorResponse is the JSON-RPC 2.0 error envelope.
type JsonRpcErrorResponse struct {
	JsonRpc string           `json:"jsonrpc"`
	Id      json.RawMessage  `json:"id"`
	Error   JsonRpcErrorBody `json:"error"`
}

type JsonRpcErrorBody struct {
	Code    int                `json:"code"`
	Message string             `json:"message"`
	Data    []JsonRpcErrorInfo `json:"data"`
}

// JsonRpcErrorInfo is a google.rpc.ErrorInfo: reason is the UPPER_SNAKE error code, domain who defines it.
type JsonRpcErrorInfo struct {
	Type     string            `json:"@type"`
	Reason   string            `json:"reason"`
	Domain   string            `json:"domain"`
	Metadata map[string]string `json:"metadata,omitempty"`
}
