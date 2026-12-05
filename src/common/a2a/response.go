package a2a

// Response's Id echoes the request's id verbatim.
type Response struct {
	JsonRpc string `json:"jsonrpc"`
	Id      any    `json:"id"`
	Result  any    `json:"result"`
}

// SendMessageResult is the ProtoJSON of SendMessageResponse's oneof; 6022 agents answer with the message variant.
type SendMessageResult struct {
	Message *Message `json:"message,omitempty"`
}

// ListTasksResult is the ProtoJSON of ListTasksResponse.
type ListTasksResult struct {
	Tasks         []any  `json:"tasks"`
	NextPageToken string `json:"nextPageToken"`
	PageSize      int    `json:"pageSize"`
	TotalSize     int    `json:"totalSize"`
}
