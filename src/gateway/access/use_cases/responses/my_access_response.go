package responses

import (
	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/gateway/access/models"
)

// MyAccessResponse is the caller's own access; Role is empty before mint, when any wallet may act.
type MyAccessResponse struct {
	CallerId    string             `json:"callerId"`
	Kind        string             `json:"kind"        enums:"wallet,api_key"`
	Role        string             `json:"role"        enums:"owner,agent,member"`
	Permissions access.Permissions `json:"permissions"`
	Minted      bool               `json:"minted"`
}

func ToMyAccessResponse(caller *models.Caller) *MyAccessResponse {
	return &MyAccessResponse{
		CallerId:    caller.Id,
		Kind:        caller.Kind,
		Role:        caller.Role,
		Permissions: caller.Permissions,
		Minted:      caller.Minted,
	}
}
