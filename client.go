package amberenergy

import (
	"net/http"

	"github.com/tlm/amberenergy/client"
	"github.com/tlm/amberenergy/sites"
)

type Config struct {
	APIToken string
	Host     string

	Client *http.Client
}

type Client struct {
	client       *http.Client
	requestMaker *client.HostRequestMaker
}

func NewClient(config Config) *Client {
	var httpClient *http.Client
	if config.Client != nil {
		httpClient = config.Client
	}

	if httpClient == nil {
		httpClient = &http.Client{}
	}

	transport := http.DefaultTransport
	if httpClient.Transport != nil {
		transport = httpClient.Transport
	}
	transport = &client.AuthTransport{
		APIToken:      config.APIToken,
		NextTransport: transport,
	}

	httpClient.Transport = transport

	return &Client{
		client: httpClient,
		requestMaker: &client.HostRequestMaker{
			Host: config.Host,
		},
	}
}

func (c *Client) Sites() *sites.Client {
	return sites.NewClient(c.client, c.requestMaker)
}
