package client

import (
	"net/http"
)

type AuthTransport struct {
	APIToken string

	NextTransport http.RoundTripper
}

const (
	headerAuthorization = "Authorization"
)

func (a *AuthTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	req2.Header.Set(headerAuthorization, "Bearer "+a.APIToken)
	return a.NextTransport.RoundTrip(req2)
}
