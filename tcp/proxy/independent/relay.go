package main

import (
	"errors"
	"net"
	"sync"

	"go-network/tcp/proxy"
)

// Each direction copies and handles its own failure. The wait group keeps
// the handler alive until both copies have returned.
func relay(client, backend *net.TCPConn) error {
	var copies sync.WaitGroup
	var toBackend, toClient error
	copies.Add(2)
	go func() {
		defer copies.Done()
		toBackend = proxy.Transfer(backend, client)
		if toBackend != nil {
			client.Close()
			backend.Close()
		}
	}()
	go func() {
		defer copies.Done()
		toClient = proxy.Transfer(client, backend)
		if toClient != nil {
			client.Close()
			backend.Close()
		}
	}()
	copies.Wait()
	return errors.Join(toBackend, toClient)
}
