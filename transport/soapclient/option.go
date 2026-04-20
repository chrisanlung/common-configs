package soapclient

import (
	"context"
	"crypto/tls"
	"time"
)

type ClientOption interface {
	Apply(ctx context.Context, client *Client) error
}

type loggingOption struct {
	database string
	stdout   bool
}

type insecureSkipVerifyOption struct {
	insecureSkipVerify bool
}

type timeoutClientOption struct {
	timeout time.Duration
}

func (o *loggingOption) Apply(_ context.Context, client *Client) error {
	client.transport.logging = &clientLogging{
		Stdout:   o.stdout,
		Database: o.database,
	}
	return nil
}

func (o *insecureSkipVerifyOption) Apply(_ context.Context, client *Client) error {
	if o.insecureSkipVerify {
		if client.transport.transport.TLSClientConfig == nil {
			client.transport.transport.TLSClientConfig = &tls.Config{} //nolint:gosec
		}
		client.transport.transport.TLSClientConfig.InsecureSkipVerify = o.insecureSkipVerify
	}
	return nil
}

func (o *timeoutClientOption) Apply(_ context.Context, client *Client) error {
	client.httpClient.Timeout = o.timeout
	return nil
}

func WithLogging(stdout bool, database string) ClientOption {
	return &loggingOption{stdout: stdout, database: database}
}

func WithInsecureSkipVerify(insecureSkipVerify bool) ClientOption {
	return &insecureSkipVerifyOption{insecureSkipVerify: insecureSkipVerify}
}

func WithTimeout(timeout time.Duration) ClientOption {
	return &timeoutClientOption{timeout: timeout}
}
