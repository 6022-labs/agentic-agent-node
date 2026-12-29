package requests

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/6022-labs/agentic-agent-node/src/common/access"
	"github.com/6022-labs/agentic-agent-node/src/common/errors"
)

const maxNameLength = 64

// AccessGrantFieldsRequest is embedded by the requests that write a grant.
type AccessGrantFieldsRequest struct {
	Name        string             `json:"name"`
	Permissions access.Permissions `json:"permissions"`
}

func (r *AccessGrantFieldsRequest) ValidateAndSanitize() error {
	r.Name = strings.TrimSpace(r.Name)
	if r.Name == "" || utf8.RuneCountInString(r.Name) > maxNameLength {
		return errors.NewValidationError("name", "must be 1 to "+strconv.Itoa(maxNameLength)+" characters")
	}
	if len(r.Permissions) == 0 {
		return errors.NewValidationError("permissions", "must open at least one scope")
	}
	for scope, level := range r.Permissions {
		if !scope.IsValid() {
			return errors.NewValidationError("permissions", "unknown scope "+strconv.Quote(scope.String()))
		}
		if !level.IsValid() {
			return errors.NewValidationError("permissions", "the "+scope.String()+" level must be read or write")
		}
	}
	return nil
}
