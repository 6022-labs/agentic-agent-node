package models

import "github.com/6022-labs/agentic-agent-node/src/common/access"

// Caller is the authenticated wallet or API key behind a request; Role is empty before mint.
type Caller struct {
	Id          string
	Kind        string
	Role        string
	Permissions access.Permissions
	Minted      bool
}
