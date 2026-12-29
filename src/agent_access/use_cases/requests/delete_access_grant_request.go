package requests

import "github.com/google/uuid"

type DeleteAccessGrantRequest struct {
	Id uuid.UUID `uri:"id" json:"-"`
}
