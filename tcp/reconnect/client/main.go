package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"
)

func main() {
	address := "127.0.0.1:1234"
	if len(os.Args) > 1 {
		address = os.Args[1]
	}

	input := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("start connect", address)
		conn, err := net.Dial("tcp", address)
		if err != nil {
			fmt.Println(err)
		} else {
			fmt.Println("connect", address, "success")
			inputClosed := handleConnection(conn, input)
			if err := conn.Close(); err != nil {
				fmt.Println(err)
			}
			if inputClosed {
				return
			}
		}
		time.Sleep(3 * time.Second)
	}
}

// handleConnection reports whether the input stream has ended.
func handleConnection(conn net.Conn, input *bufio.Reader) bool {
	replies := bufio.NewReader(conn)
	for {
		fmt.Print(">> ")
		line, err := input.ReadString('\n')
		if err != nil {
			if !errors.Is(err, io.EOF) {
				fmt.Println(err)
				return true
			}
			if line == "" {
				return true
			}
		}
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if _, err := fmt.Fprintln(conn, line); err != nil {
			fmt.Println(err)
			return false
		}
		if strings.TrimSpace(line) == "STOP" {
			return false
		}
		reply, err := replies.ReadString('\n')
		if err != nil {
			fmt.Println(err)
			return false
		}
		fmt.Print("->: " + reply)
	}
}
