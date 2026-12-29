package access

import "slices"

// Scope is one area of the agent a grant opens.
type Scope string

const (
	ScopeIdentity Scope = "identity"
	ScopeLlm      Scope = "llm"
	ScopeTools    Scope = "tools"
	ScopeMemory   Scope = "memory"
	ScopePayments Scope = "payments"
	ScopeAccess   Scope = "access"
)

func GetAllScopes() []Scope {
	return []Scope{ScopeIdentity, ScopeLlm, ScopeTools, ScopeMemory, ScopePayments, ScopeAccess}
}

func (s Scope) String() string {
	return string(s)
}

func (s Scope) IsValid() bool {
	return slices.Contains(GetAllScopes(), s)
}
