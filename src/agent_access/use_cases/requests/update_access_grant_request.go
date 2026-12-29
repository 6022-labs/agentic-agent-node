package requests

import "github.com/google/uuid"

// UpdateAccessGrantRequest replaces a grant's name and permissions; its expiry is fixed.
type UpdateAccessGrantRequest struct {
	AccessGrantFieldsRequest
	Id uuid.UUID `uri:"id" json:"-"`
}
