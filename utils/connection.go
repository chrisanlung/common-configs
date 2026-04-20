package utils

import (
	"net"
	"time"
)

func TestConnection(ip string, port string) error {
	address := net.JoinHostPort(ip, port)
	conn, err := net.DialTimeout("tcp", address, (2 * time.Second))
	if err != nil {
		return err
	}
	defer conn.Close() //nolint:errcheck
	return nil
}
