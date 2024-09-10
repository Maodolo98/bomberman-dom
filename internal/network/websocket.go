package network

import (
    "log"
    "net/http"
    "bomberman-dom/internal/game"
    "github.com/gorilla/websocket"
)

// WebSocket upgrader
var Upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin:     func(r *http.Request) bool { return true },
}

var GameState game.GameState  // Holds the state of the game (players, bombs, map)

// Global list of connected clients
var clients = make(map[*websocket.Conn]bool)

// Channel for broadcasting game state to all clients
var broadcast = make(chan game.GameState)


// HandleConnections handles incoming WebSocket connections and player actions
func HandleConnections(w http.ResponseWriter, r *http.Request) {
    conn, err := Upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("Error upgrading to WebSocket: %v", err)
        return
    }

    clients[conn] = true  // Add the new connection to the list of clients
    log.Printf("New player connected: %v", conn.RemoteAddr())

    defer CloseConnection(conn)

    // Handle incoming player actions
    for {
        var playerAction game.PlayerAction
        err := conn.ReadJSON(&playerAction)
        if err != nil {
            log.Printf("Error reading player action: %v", err)
            break
        }

        // Process the player's action (move, place bomb, etc.)
        ReceivePlayerAction(conn, playerAction)
    }
}

// HandleBroadcasts continuously listens for game state updates and broadcasts them to all clients
func HandleBroadcasts() {
    for {
        gameState := <-broadcast
        BroadcastGameState(gameState)
    }
}

// BroadcastGameState sends the current game state to all connected clients
func BroadcastGameState(gameState game.GameState) {
    for conn := range clients {
        err := conn.WriteJSON(gameState)
        if err != nil {
            log.Printf("Error broadcasting game state: %v", err)
            conn.Close()
            delete(clients, conn)
        }
    }
}

// ReceivePlayerAction processes the actions received from the player and updates the game state
func ReceivePlayerAction(conn *websocket.Conn, action game.PlayerAction) {
    switch action.Action {
    case "move":
        for i := range GameState.Players {
            if GameState.Players[i].Username == action.PlayerID {
                game.MovePlayer(&GameState.Players[i], action.Direction, GameState.Map)
            }
        }
    case "place_bomb":
        for i := range GameState.Players {
            if GameState.Players[i].Username == action.PlayerID {
                game.HandleBombPlacement(&GameState.Players[i])
            }
        }
    }

    // Broadcast the updated game state after processing the action
    broadcast <- GameState
}

// CloseConnection handles player disconnection
func CloseConnection(conn *websocket.Conn) {
    log.Printf("Player disconnected: %v", conn.RemoteAddr())
    conn.Close()
    delete(clients, conn)
}
