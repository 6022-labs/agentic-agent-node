package errors

import stderrors "errors"

// ErrUnknownCollection means the chain's collections manager does not govern the address.
var ErrUnknownCollection = stderrors.New("is not a 6022 agent collection")
