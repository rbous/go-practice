package main

import (
	"log"
	"net"
	"strings"
)

func main() {
	address := "localhost:6001"

	addr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		log.Fatalf("error resolving udp address: %v", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatalf("error creating udp listener: %v", err)
	}
	defer conn.Close()

	log.Printf("udp server listening on %s", address)

	buffer := make([]byte, 4096)
	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Printf("error reading udp packet: %v", err)
			continue
		}

		message := strings.TrimSpace(string(buffer[:n]))
		log.Printf("from %s: %s", clientAddr.String(), message)

		if strings.EqualFold(message, "exit") {
			log.Printf("client %s sent exit", clientAddr.String())
		}
	}
}
