package errors

import stderrors "errors"

// ErrJobCancelRequested ends a running job's ctx when someone asked to cancel it.
var ErrJobCancelRequested = stderrors.New("job cancel requested")
