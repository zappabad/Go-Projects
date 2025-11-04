package main

import (
	"fmt"
	"log"

	"github.com/gorilla/websocket"
)

func main() {
	// Example WebSocket connection (replace with actual URL)
	url := "ws://localhost:8080/ws"
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatalf("Failed to connect to WebSocket: %v", err)
	}
	defer conn.Close()
	fmt.Println("Connected to WebSocket server")

	// Example message send and receive
	message := []byte("Hello, WebSocket!")
	if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
		log.Fatalf("Failed to send message: %v", err)
	}
	fmt.Println("Sent message:", string(message))
	_, recvMessage, err := conn.ReadMessage()
	if err != nil {
		log.Fatalf("Failed to read message: %v", err)
	}
	fmt.Println("Received message:", string(recvMessage))
}
