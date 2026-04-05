package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	address := "localhost:6001"

	serverAddr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		log.Fatalf("error resolving udp server address: %v", err)
	}

	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		log.Fatalf("error creating udp client: %v", err)
	}
	defer conn.Close()

	log.Printf("udp client sending to %s", address)
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				log.Printf("stdin error: %v", err)
			}
			return
		}

		line := scanner.Text()
		_, err := conn.Write([]byte(line + "\n"))
		if err != nil {
			log.Printf("error sending udp packet: %v", err)
			return
		}

		if strings.EqualFold(strings.TrimSpace(line), "exit") {
			log.Printf("exiting udp client")
			return
		}
	}
}
