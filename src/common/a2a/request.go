package a2a

import "encoding/json"

type Request struct {
	JsonRpc string          `json:"jsonrpc"`
	Id      json.RawMessage `json:"id"      swaggertype:"string"`
	Method  Method          `json:"method"`
	Params  Params          `json:"params"`
}

// Params holds the params 6022 agents read, across every method.
type Params struct {
	Message       Message                   `json:"message"`
	Configuration *SendMessageConfiguration `json:"configuration,omitempty"`
	// Id names the task of GetTask and CancelTask.
	Id        string `json:"id,omitempty"`
	ContextId string `json:"contextId,omitempty"`
	Status    string `json:"status,omitempty"`
	PageSize  *int   `json:"pageSize,omitempty"`
	PageToken string `json:"pageToken,omitempty"`
	// StatusTimestampAfter and IncludeArtifacts are ListTasks params.
	StatusTimestampAfter string `json:"statusTimestampAfter,omitempty"`
	IncludeArtifacts     bool   `json:"includeArtifacts,omitempty"`
}

// SendMessageConfiguration asks for a task at once instead of waiting for the answer.
type SendMessageConfiguration struct {
	ReturnImmediately bool `json:"returnImmediately"`
}
