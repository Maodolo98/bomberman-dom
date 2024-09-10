package handlers

import (
    "bomberman-dom/internal/game"
    "bomberman-dom/internal/network"
    "log"
    "github.com/gorilla/websocket"
)

// PlayerConnectHandler is called when a new player connects to the server
func PlayerConnectHandler(conn *websocket.Conn, username string) {
    // Initialize the player session and add to the game state
    newPlayer := game.CreatePlayer(username, game.Position{0, 0}) // Assuming a starting position
    network.GameState.Players = append(network.GameState.Players, newPlayer)

    log.Printf("Player connected: %s", username)

    // Broadcast updated game state to all clients
    network.BroadcastGameState(network.GameState)
}

// PlayerActionHandler handles the actions received from the player via WebSocket
func PlayerActionHandler(conn *websocket.Conn, action game.PlayerAction) {
    switch action.Action {
    case "move":
        for i := range network.GameState.Players {
            if network.GameState.Players[i].Username == action.PlayerID {
                game.MovePlayer(&network.GameState.Players[i], action.Direction, network.GameState.Map)
            }
        }
    case "place_bomb":
        for i := range network.GameState.Players {
            if network.GameState.Players[i].Username == action.PlayerID {
                game.HandleBombPlacement(&network.GameState.Players[i])
            }
        }
    }

    // After processing the action, broadcast the updated game state
    network.BroadcastGameState(network.GameState)
}

// PlayerDisconnectHandler handles a player's disconnection
func PlayerDisconnectHandler(conn *websocket.Conn, playerID string) {
    for i := range network.GameState.Players {
        if network.GameState.Players[i].Username == playerID {
            network.GameState.Players = append(network.GameState.Players[:i], network.GameState.Players[i+1:]...)
            break
        }
    }

    log.Printf("Player disconnected: %s", playerID)

    // Broadcast updated game state to all clients
    network.BroadcastGameState(network.GameState)
}
