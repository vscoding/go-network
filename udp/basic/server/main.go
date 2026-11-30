package main

import (
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide a port number!")
		return
	}
	address, err := net.ResolveUDPAddr("udp4", ":"+os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}
	conn, err := net.ListenUDP("udp4", address)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer conn.Close()
	fmt.Println("listen on", conn.LocalAddr())

	buffer := make([]byte, 1024)
	for {
		n, client, err := conn.ReadFromUDP(buffer)
		if err != nil {
			fmt.Println(err)
			return
		}
		line := strings.TrimSpace(string(buffer[:n]))
		fmt.Println("->", line)
		if line == "STOP" {
			fmt.Println("Exiting UDP server!")
			return
		}
		reply := strconv.Itoa(rand.IntN(1000) + 1)
		fmt.Println("data:", reply)
		if _, err := conn.WriteToUDP([]byte(reply), client); err != nil {
			fmt.Println(err)
			return
		}
	}
}
