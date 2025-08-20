package client

import (
	"net/http"
	"strconv"
	"time"
)

type RateLimitInfo struct {
	Limit     int
	Remaining int
	Reset     time.Duration
	Policy    string
}

const (
	headerLimit     = "RateLimit-Limit"
	headerRemaining = "RateLimit-Remaining"
	headerReset     = "RateLimit-Reset"
	headerPolicy    = "RateLimit-Policy"
)

func RateLimitInfoFromHeader(header http.Header) RateLimitInfo {
	var rval RateLimitInfo

	if limitStr := header.Get(headerLimit); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err == nil {
			rval.Limit = limit
		}
	}

	if remainingStr := header.Get(headerRemaining); remainingStr != "" {
		remaining, err := strconv.Atoi(remainingStr)
		if err == nil {
			rval.Remaining = remaining
		}
	}

	if resetStr := header.Get(headerReset); resetStr != "" {
		resetSeconds, err := strconv.Atoi(resetStr)
		if err == nil {
			rval.Reset = time.Second * time.Duration(resetSeconds)
		}
	}

	rval.Policy = header.Get(headerPolicy)

	return rval
}
