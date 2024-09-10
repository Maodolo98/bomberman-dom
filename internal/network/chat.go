package network

import (
    "log"
    "github.com/gorilla/websocket"
)

// ChatMessage represents a simple chat message
type ChatMessage struct {
    Player string `json:"player"`
    Text   string `json:"text"`
}

// Channel to broadcast chat messages to all clients
var chatBroadcast = make(chan ChatMessage)

// HandleChatMessage handles chat message sending and receiving
func HandleChatMessage(conn *websocket.Conn, message ChatMessage) {
    // Broadcast the chat message to all clients
    BroadcastChatMessage(message)
}

// BroadcastChatMessage sends a chat message to all connected clients
func BroadcastChatMessage(message ChatMessage) {
    for conn := range clients {
        err := conn.WriteJSON(message)
        if err != nil {
            log.Printf("Error broadcasting chat message: %v", err)
            conn.Close()
            delete(clients, conn)
        }
    }
}

// ReceiveChatMessage reads chat messages from the client and broadcasts them
func ReceiveChatMessage(conn *websocket.Conn) {
    for {
        var message ChatMessage
        err := conn.ReadJSON(&message)
        if err != nil {
            log.Printf("Error receiving chat message: %v", err)
            break
        }

        // Broadcast the received chat message
        chatBroadcast <- message
    }
}
