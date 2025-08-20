package client

import (
	"context"
	"net/http"
)

type HostRequestMaker struct {
	Host string
}

type RequestMaker interface {
	NewRequestWithContext(
		context.Context, string, string, any,
	) (*http.Request, error)
}

func (h *HostRequestMaker) NewRequestWithContext(
	ctx context.Context, method string, path string, body any,
) (*http.Request, error) {
	url := h.Host + path
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, err
	}

	return req, nil
}
