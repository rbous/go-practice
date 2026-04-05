package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	dialer := websocket.DefaultDialer
	conn, _, err := dialer.Dial("ws://localhost:8080/ws", http.Header{})
	if err != nil {
		fmt.Printf("client could not connect to server: %v", err)
		return
	}
	fmt.Println("connected to server.")
	defer conn.Close()

	for {
		time.Sleep(time.Second * 5)
		if err = conn.WriteMessage(websocket.PingMessage, []byte{}); err != nil {
			fmt.Printf("error sending ping to server: %v", err)
		}
		if err = conn.WriteMessage(websocket.TextMessage, []byte("test? ")); err != nil {
			fmt.Printf("error writing message to server: %v", err)
		}
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			fmt.Printf("error reading message from server: %v", err)
		}
		fmt.Printf("type=%d payload=%s\n", msgType, msg)
	}
}
