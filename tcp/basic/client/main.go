package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
)

func main() {
	address := "127.0.0.1:1234"
	if len(os.Args) > 1 {
		address = os.Args[1]
	}

	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()

	input := bufio.NewReader(os.Stdin)
	replies := bufio.NewReader(conn)
	for {
		fmt.Print(">> ")
		line, err := input.ReadString('\n')
		if err != nil {
			if !errors.Is(err, io.EOF) {
				fmt.Println(err)
				return
			}
			if line == "" {
				return
			}
		}
		line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
		if _, err := fmt.Fprintln(conn, line); err != nil {
			fmt.Println(err)
			return
		}
		if strings.TrimSpace(line) == "STOP" {
			fmt.Println("TCP client exiting...")
			return
		}
		reply, err := replies.ReadString('\n')
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Print("->: " + reply)
	}
}
