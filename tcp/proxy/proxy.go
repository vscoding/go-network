// Package proxy provides connection setup shared by the two relay examples.
package proxy

import (
	"fmt"
	"io"
	"log"
	"net"
)

// Run listens for clients and dials a separate backend connection for each one.
func Run(args []string, relay func(client, backend *net.TCPConn) error) error {
	listenAddress := ":3306"
	backendAddress := "172.100.1.100:3306"
	if len(args) > 0 {
		listenAddress = args[0]
	}
	if len(args) > 1 {
		backendAddress = args[1]
	}

	address, err := net.ResolveTCPAddr("tcp4", listenAddress)
	if err != nil {
		return err
	}
	listener, err := net.ListenTCP("tcp4", address)
	if err != nil {
		return err
	}
	defer listener.Close()
	log.Printf("listen on %s, forwarding to %s", listener.Addr(), backendAddress)

	for {
		client, err := listener.AcceptTCP()
		if err != nil {
			return err
		}
		go func() {
			defer client.Close()
			target, err := net.ResolveTCPAddr("tcp", backendAddress)
			if err != nil {
				log.Printf("resolve backend: %v", err)
				return
			}
			backend, err := net.DialTCP("tcp", nil, target)
			if err != nil {
				log.Printf("dial backend: %v", err)
				return
			}
			defer backend.Close()
			if err := relay(client, backend); err != nil {
				log.Printf("relay: %v", err)
			}
		}()
	}
}

// Transfer copies one direction and forwards EOF as a TCP half-close.
func Transfer(dst, src *net.TCPConn) error {
	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("copy to %s: %w", dst.RemoteAddr(), err)
	}
	return dst.CloseWrite()
}
