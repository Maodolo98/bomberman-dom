package game

import (
    "math/rand"
)

// Constants to define different types of blocks
const (
    Empty        = 0 // Empty space
    IndestructibleWall = 1 // Indestructible wall
    DestructibleBlock  = 2 // Destructible block
)

// GenerateMap crée la carte du jeu avec des murs indestructibles et des blocs destructibles placés aléatoirement
func GenerateMap() [][]int {
    rows := 13 // Size of the map, rows
    cols := 13 // Size of the map, columns

    gameMap := make([][]int, rows)
    for i := range gameMap {
        gameMap[i] = make([]int, cols)
    }

    // Place indestructible walls in a checkerboard pattern
    for row := 0; row < rows; row++ {
        for col := 0; col < cols; col++ {
            if row%2 == 1 && col%2 == 1 {
                gameMap[row][col] = IndestructibleWall // Place indestructible wall
            } else {
                // Randomly place destructible blocks or leave spaces empty
                if rand.Float64() < 0.7 { // 70% chance of placing a destructible block
                    gameMap[row][col] = DestructibleBlock
                } else {
                    gameMap[row][col] = Empty
                }
            }
        }
    }

    return gameMap
}


// PlacePlayerAtStart place un joueur dans sa position de départ (dans les coins)
func PlacePlayerAtStart(player *Player, gameMap [][]int) {
    // Clear the starting area for the player (ensure no destructible blocks around the player)
    x, y := player.Position.X, player.Position.Y

    // Mark the player's starting position as empty
    gameMap[x][y] = Empty

    // Clear adjacent spaces to ensure safe starting space
    directions := []Position{
        {X: 0, Y: 1},  // Right
        {X: 1, Y: 0},  // Down
        {X: 0, Y: -1}, // Left
        {X: -1, Y: 0}, // Up
    }

    for _, dir := range directions {
        newX, newY := x+dir.X, y+dir.Y
        if newX >= 0 && newX < len(gameMap) && newY >= 0 && newY < len(gameMap[0]) {
            gameMap[newX][newY] = Empty // Clear adjacent block
        }
    }
}
