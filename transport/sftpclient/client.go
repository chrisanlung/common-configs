package sftpclient

import (
	"github.com/yourorg/common-configs/config"
	"context"
	"errors"
)

var (
	errSftpClientConnNotFound = errors.New("GRPC client connection not found")

	Manager IManager
)

func Init(ctx context.Context, config config.Config) {

}
