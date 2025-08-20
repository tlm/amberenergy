package sites

import (
	ambererrors "github.com/tlm/amberenergy/errors"
)

const (
	ErrorRequestDateRange     ambererrors.ConstError = "request date range outside of allowed range"
	ErrorRequestIntervalRange ambererrors.ConstError = "request interval outside of allowed range"
	ErrorSiteNotFound         ambererrors.ConstError = "site not found"
)
