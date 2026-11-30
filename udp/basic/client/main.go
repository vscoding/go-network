package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide a host:port string")
		return
	}
	address, err := net.ResolveUDPAddr("udp4", os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	conn, err := net.DialUDP("udp4", nil, address)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()
	fmt.Println("The UDP server is", conn.RemoteAddr())

	input := bufio.NewScanner(os.Stdin)
	buffer := make([]byte, 1024)
	for {
		fmt.Print(">> ")
		if !input.Scan() {
			if err := input.Err(); err != nil {
				fmt.Println(err)
			}
			return
		}
		line := input.Text()
		if _, err := conn.Write([]byte(line + "\n")); err != nil {
			fmt.Println(err)
			return
		}
		if strings.TrimSpace(line) == "STOP" {
			fmt.Println("Exiting UDP client!")
			return
		}
		n, _, err := conn.ReadFromUDP(buffer)
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Printf("Reply: %s\n", buffer[:n])
	}
}
