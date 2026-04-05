package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"time"
)

func handleConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		log.Printf("connection closed: %s", conn.RemoteAddr().String())
	}()

	log.Printf("client connected: %s", conn.RemoteAddr().String())
	reader := bufio.NewReader(conn)

	for {
		timeout := time.Second * 60

		err := conn.SetDeadline(time.Now().Add(timeout))
		if err != nil {
			log.Printf("error setting connection deadlines: %v", err)
		}

		message, err := reader.ReadString('\n')
		if err != nil {
			var netErr net.Error
			if errors.As(err, &netErr) && netErr.Timeout() {
				log.Printf("connection timed out: %v", err)
			} else if errors.Is(err, io.EOF) {
				log.Printf("client closed connection")
			} else {
				log.Printf("error reading connection: %v", err)
			}
			return
		}

		message = strings.TrimSpace(message)
		fmt.Println(message)

		response := fmt.Sprintf("server received: %s\n", message)

		_, err = conn.Write([]byte(response))
		if err != nil {
			log.Printf("error writing connection: %v", err)
			return
		}

		if strings.ToLower(message) == "exit" {
			log.Printf("client requested to close the connection")
			return
		}
	}
}

func main() {
	address := "localhost:6000"

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("error creating listener: %v", err)
	}

	defer listener.Close()

	log.Printf("server listening on %s", address)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("error accepting connection: %v", err)
			continue
		}
		go handleConnection(conn)
	}
}
