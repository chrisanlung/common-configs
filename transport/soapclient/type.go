package soapclient

import (
	"context"
	"github.com/tiaguinho/gosoap"
	"net/http"
)

type IManager interface {
	GetDefaultClient() *Client
	NewClient(ctx context.Context, opts ...ClientOption) (*Client, error)
}

type managerImpl struct {
	defaultClient *Client
}

type Client struct {
	httpClient    *http.Client
	transport     *loggingTransport
	soapClientMap map[string]*gosoap.Client
}

type clientLogging struct {
	Database string `yaml:"database"`
	Stdout   bool   `yaml:"stdout"`
}

type loggingTransport struct {
	transport *http.Transport
	logging   *clientLogging
}
