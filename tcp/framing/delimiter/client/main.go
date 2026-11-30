package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"go-network/tcp/framing/delimiter"
)

func main() {
	address := "127.0.0.1:1235"
	if len(os.Args) > 1 {
		address = os.Args[1]
	}
	conn, err := net.Dial("tcp", address)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()
	fmt.Printf("connect to %s\n", address)

	// Either direction can terminate the session. Both can report their result.
	done := make(chan error, 2)
	go func() { done <- writeFrames(conn) }()
	go func() { done <- readFrames(conn) }()
	fmt.Println(<-done)
}

func writeFrames(conn net.Conn) error {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	const batchSize = 3
	for range ticker.C {
		for i := range batchSize {
			frame := uuid.NewString() + "-" + strings.Repeat(strconv.Itoa(i+1), batchSize) + string(delimiter.Delimiter)
			fmt.Println("Send to server >", frame)
			if _, err := fmt.Fprint(conn, frame); err != nil {
				return err
			}
		}
	}
	return nil
}

func readFrames(conn net.Conn) error {
	reader := bufio.NewReader(conn)
	for {
		frame, err := reader.ReadString(delimiter.Delimiter)
		if err != nil {
			return err
		}
		fmt.Println("Receive from server >", frame)
	}
}
