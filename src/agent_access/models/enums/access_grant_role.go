package enums

// AccessGrantRole says why the holder has access; owner and agent are always wallets.
type AccessGrantRole string

const (
	AccessGrantRoleOwner  AccessGrantRole = "owner"
	AccessGrantRoleAgent  AccessGrantRole = "agent"
	AccessGrantRoleMember AccessGrantRole = "member"
)

func (r AccessGrantRole) String() string {
	return string(r)
}

// IsSystem reports a grant the node maintains itself: full access, never edited.
func (r AccessGrantRole) IsSystem() bool {
	return r == AccessGrantRoleOwner || r == AccessGrantRoleAgent
}
