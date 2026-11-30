package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"

	"go-network/tcp/framing/delimiter"
)

func main() {
	port := "1235"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	listener, err := net.Listen("tcp4", ":"+port)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer listener.Close()
	fmt.Println("start server at", listener.Addr())

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
			return
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	for {
		frame, err := reader.ReadString(delimiter.Delimiter)
		if err != nil {
			if !errors.Is(err, io.EOF) {
				fmt.Println(err)
			}
			return
		}
		fmt.Println("Receive from client >", frame)
		reply := strings.ToUpper(frame)
		if _, err := fmt.Fprint(conn, reply); err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("Reply to client >", reply)
	}
}
