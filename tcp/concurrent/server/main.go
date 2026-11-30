package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync/atomic"
)

func main() {
	port := "1234"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}

	listener, err := net.Listen("tcp4", ":"+port)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer listener.Close()
	fmt.Println("listen on", listener.Addr())

	var accepted atomic.Int64
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
			return
		}
		accepted.Add(1)
		go handleConnection(conn, &accepted)
	}
}

func handleConnection(conn net.Conn, accepted *atomic.Int64) {
	defer conn.Close()
	requests := bufio.NewReader(conn)
	for {
		request, err := requests.ReadString('\n')
		if err != nil {
			if !errors.Is(err, io.EOF) {
				fmt.Println(err)
			}
			return
		}
		line := strings.TrimSpace(request)
		if line == "STOP" {
			return
		}
		fmt.Println(line)
		if _, err := fmt.Fprintln(conn, accepted.Load()); err != nil {
			fmt.Println(err)
			return
		}
	}
}
