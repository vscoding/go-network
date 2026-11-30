package main

import (
	"log"
	"os"

	"go-network/tcp/proxy"
)

func main() {
	if err := proxy.Run(os.Args[1:], relay); err != nil {
		log.Fatal(err)
	}
}
