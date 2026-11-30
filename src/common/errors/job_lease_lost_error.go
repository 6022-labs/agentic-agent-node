package errors

import stderrors "errors"

// ErrJobLeaseLost ends a job's ctx when its replica lost the lease, so another replica may run it.
var ErrJobLeaseLost = stderrors.New("job lease lost")
