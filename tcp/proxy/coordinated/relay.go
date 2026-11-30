package main

import (
	"errors"
	"net"

	"go-network/tcp/proxy"
)

// Each copy reports its result to the handler. The handler decides when a
// failure should interrupt the other direction.
func relay(client, backend *net.TCPConn) error {
	results := make(chan error)
	go func() { results <- proxy.Transfer(backend, client) }()
	go func() { results <- proxy.Transfer(client, backend) }()

	first := <-results
	if first != nil {
		client.Close()
		backend.Close()
	}
	return errors.Join(first, <-results)
}
