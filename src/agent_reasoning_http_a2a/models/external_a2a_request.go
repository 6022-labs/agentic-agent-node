package models

import "github.com/6022-labs/agentic-agent-node/src/common/a2a"

// ExternalA2ARequest is the JSON-RPC 2.0 envelope an A2A server expects.
type ExternalA2ARequest struct {
	JsonRpc string     `json:"jsonrpc"`
	Id      string     `json:"id"`
	Method  a2a.Method `json:"method"`
	Params  a2a.Params `json:"params"`
}
