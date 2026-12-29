package responses

import (
	"github.com/6022-labs/agentic-agent-node/src/agent_access/models"
	"github.com/6022-labs/agentic-agent-node/src/common/access"
)

// GetCallerAccessResponse is the caller and what it may do; Role is empty before mint, when any wallet may act.
type GetCallerAccessResponse struct {
	CallerId    string             `json:"callerId"`
	Kind        string             `json:"kind"        enums:"wallet,api_key"`
	Role        string             `json:"role"        enums:"owner,agent,member"`
	Permissions access.Permissions `json:"permissions"`
	Minted      bool               `json:"minted"`
}

func (r *GetCallerAccessResponse) FromModel(grant *models.AccessGrant) {
	r.CallerId = grant.CallerId()
	r.Kind = grant.Kind.String()
	r.Role = grant.Role.String()
	r.Permissions = grant.EffectivePermissions()
	r.Minted = true
}
