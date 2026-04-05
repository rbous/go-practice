package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"time"
)

func getLogs(scanner *bufio.Scanner) (string, error) {
	var line string
	fmt.Print("> ")
	if scanner.Scan() {
		line = scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return line, nil
}

func sendConnection(conn net.Conn) {
	defer func() {
		conn.Close()
		log.Printf("connection closed: %s", conn.RemoteAddr().String())
	}()

	log.Printf("server connected: %s", conn.RemoteAddr().String())
	scanner := bufio.NewScanner(os.Stdin)

	for {
		timeout := time.Second * 15

		err := conn.SetDeadline(time.Now().Add(timeout))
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

		logs, err := getLogs(scanner)
		if err != nil {
			log.Printf("error reading logs: %v", err)
			return
		}

		_, err = conn.Write([]byte(logs + "\n"))
		if err != nil {
			log.Printf("error writing logs to the server: %s", err.Error())
			return
		}

		if strings.ToLower(strings.TrimSpace(logs)) == "exit" {
			log.Printf("exiting connection")
			return
		}
	}
}

func main() {
	address := "localhost:6000"

	dialer, err := net.Dial("tcp", address)
	if err != nil {
		log.Fatalf("error creating dialer: %v", err)
	}

	defer dialer.Close()

	sendConnection(dialer)
}
