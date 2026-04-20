package sshclient

import (
	"context"
	"golang.org/x/crypto/ssh"
	"sync"
	"time"
)

type IManager interface {
	initClient(ctx context.Context, clientId string, config ssh.Config) (client *ssh.Client, err error)
	GetClient(ctx context.Context, clientId string) (client *ssh.Client, err error)
}

type managerImpl struct {
	clientMap map[string]*SSHClient
}

type SSHClient struct {
	client      *ssh.Client
	config      *ssh.ClientConfig
	idleTimer   *time.Timer
	id          string
	address     string
	idleTimeout time.Duration
	mu          sync.Mutex
}
