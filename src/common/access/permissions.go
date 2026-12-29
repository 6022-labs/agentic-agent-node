package access

// Permissions maps each opened scope to its level; an absent scope is closed.
type Permissions map[Scope]Level

// NewFullPermissions opens every scope, including ones added later.
func NewFullPermissions() Permissions {
	permissions := Permissions{}
	for _, scope := range GetAllScopes() {
		permissions[scope] = LevelWrite
	}
	return permissions
}

func (p Permissions) Allows(scope Scope, level Level) bool {
	return p[scope].Includes(level)
}
