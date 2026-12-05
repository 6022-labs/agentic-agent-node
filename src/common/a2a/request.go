package a2a

import "encoding/json"

type Request struct {
	JsonRpc string          `json:"jsonrpc"`
	Id      json.RawMessage `json:"id"      swaggertype:"string"`
	Method  Method          `json:"method"`
	Params  Params          `json:"params"`
}

// Params holds the params 6022 agents read: message for SendMessage, pageSize for ListTasks.
type Params struct {
	Message  Message `json:"message"`
	PageSize *int    `json:"pageSize,omitempty"`
}
