package network

import (
    "bomberman-dom/internal/game"
    "log"
)

// SyncPlayerPositions synchronizes the positions of all players between the server and clients
func SyncPlayerPositions(players []game.Player) {
    for conn := range clients {
        err := conn.WriteJSON(players)
        if err != nil {
            log.Printf("Error syncing player positions: %v", err)
            conn.Close()
            delete(clients, conn)
        }
    }
}

// SyncBombs synchronizes the bombs placed in the game between the server and clients
func SyncBombs(bombs []game.Bomb) {
    for conn := range clients {
        err := conn.WriteJSON(bombs)
        if err != nil {
            log.Printf("Error syncing bombs: %v", err)
            conn.Close()
            delete(clients, conn)
        }
    }
}

// SyncExplosions is no longer needed since we are handling explosions using bombs directly.
// Remove SyncExplosions and handle explosions within the bomb synchronization process.

// HandleBombExplosion processes the bomb explosion and synchronizes it with the clients
func HandleBombExplosion(bomb game.Bomb) {
    // Perform explosion logic based on bomb range
    for i := 0; i < bomb.Range; i++ {
        game.DestroyBlock(bomb.Position.X+i, bomb.Position.Y)
        game.DestroyBlock(bomb.Position.X-i, bomb.Position.Y)
        game.DestroyBlock(bomb.Position.X, bomb.Position.Y+i)
        game.DestroyBlock(bomb.Position.X, bomb.Position.Y-i)
    }

    // After explosion, deactivate the bomb
    bomb.IsActive = false
}

// SyncGame synchronizes the entire game state with all clients
func SyncGame(gameState game.GameState) {
    for conn := range clients {
        err := conn.WriteJSON(gameState)
        if err != nil {
            log.Printf("Error syncing game state: %v", err)
            conn.Close()
            delete(clients, conn)
        }
    }
}
