package models

import (
	"math"
	"math/rand"
	"sort"
	"time"

	"github.com/google/uuid"
)

type Map [][]string

// NewMap creates a new game map of the given size with walls around the edges and empty spaces inside.
func NewMap(size int) *Map {
	m := make(Map, size)
	for i := range m {
		m[i] = make([]string, size)
		for j := range m[i] {
			// Set walls at the edges of the map
			if i == 0 || j == 0 || i == size-1 || j == size-1 {
				m[i][j] = "wall"
			} else {
				m[i][j] = "empty"
			}
		}
	}
	return &m
}

// GenerateGameTerrain populates the map with "block" and "wall" elements randomly,
// leaving the rest as empty spaces.
func (m *Map) GenerateGameTerrain(numPlayers int) *Map {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := range *m {
		for j := range (*m)[i] {
			if i == 0 || j == 0 || i == len(*m)-1 || j == len(*m)-1 {
				(*m)[i][j] = "wall" // Retain walls at the edges
			} else {
				// Randomly place blocks and walls inside the map
				blockProbability := 0.5
				wallProbability := 0.1
				if j > 0 && (*m)[i][j-1] == "empty" {
					blockProbability += 0.05
				}
				if i > 0 && (*m)[i-1][j] == "empty" {
					blockProbability += 0.05
				}
				if r.Float64() < blockProbability {
					(*m)[i][j] = "block"
				} else if r.Float64() < wallProbability {
					(*m)[i][j] = "wall"
				} else {
					(*m)[i][j] = "empty"
				}
			}
		}
	}
	return m
}

// GenerateStartingAreas selects empty positions on the map for players to start, 
// ensuring enough distance between players.
func (m *Map) GenerateStartingAreas(players map[uuid.UUID]*Player) map[uuid.UUID]*Position {
	playerPositions := map[uuid.UUID]*Position{}

	// Collect all empty cells where players can start
	emptyCells := []*Position{}
	for x := range *m {
		for y := range (*m)[x] {
			if (*m)[x][y] == "empty" {
				// Ensure the cell is part of a larger empty area (adjacent empty cells)
				if (x > 0 && (*m)[x-1][y] == "empty") || (x < len(*m)-1 && (*m)[x+1][y] == "empty") {
					if (y > 0 && (*m)[x][y-1] == "empty") || (y < len(*m)-1 && (*m)[x][y+1] == "empty") {
						p := &Position{}
						p.Update(x, y)
						emptyCells = append(emptyCells, p)
					}
				}
			}
		}
	}

	// Sort empty cells by distance from the center of the map
	sort.Slice(emptyCells, func(i, j int) bool {
		p := &Position{}
		p.Update(len(*m)/2, len(*m)/2)
		center := p
		distI := math.Sqrt(math.Pow(float64(emptyCells[i].X-center.X), 2) + math.Pow(float64(emptyCells[i].Y-center.Y), 2))
		distJ := math.Sqrt(math.Pow(float64(emptyCells[j].X-center.X), 2) + math.Pow(float64(emptyCells[j].Y-center.Y), 2))
		return distI < distJ
	})

	// Assign positions to players, ensuring enough distance between them
	for p := range players {
		for i, pos := range emptyCells {
			farEnough := true
			for _, playerPos := range playerPositions {
				if math.Sqrt(math.Pow(float64(playerPos.X-pos.X), 2)+math.Pow(float64(playerPos.Y-pos.Y), 2)) < 4 {
					farEnough = false
					break
				}
			}
			if farEnough {
				playerPositions[p] = pos
				m.MovePlayer(&Position{X: pos.X, Y: pos.Y}, pos, p.String())
				emptyCells = append(emptyCells[:i], emptyCells[i+1:]...) // Remove used cell
				break
			}
		}
	}

	return playerPositions
}

// RegeneratePosition finds a new starting position for a player by calling GenerateStartingAreas.
func (m *Map) RegeneratePosition(p *Player) *Position {
	players := map[uuid.UUID]*Player{}
	players[p.ID] = p
	playerPositions := m.GenerateStartingAreas(players)
	return playerPositions[p.ID]
}

// MovePlayer moves a player from the old position to the new position on the map.
func (m *Map) MovePlayer(oldPos, newPos *Position, id string) {
	(*m)[oldPos.X][oldPos.Y] = "empty" // Set old position to empty
	(*m)[newPos.X][newPos.Y] = id      // Mark new position with player's ID
}

// AddBomb places a bomb on the map at the given position.
func (m *Map) AddBomb(position *Position) {
	(*m)[position.X][position.Y] = "bomb"
}

// IsValid checks if a given position is valid on the map (i.e., not a wall and within bounds).
func (m *Map) IsValid(pos *Position) bool {
	return pos.X >= 0 && pos.X < len(*m) && pos.Y >= 0 && pos.Y < len((*m)[0]) && (*m)[pos.X][pos.Y] != "wall"
}

// CanMove checks if a player can move to a new position, ensuring it's valid and adjacent to the old position.
func (m *Map) CanMove(pos *Position, old *Position) bool {
	if !m.IsValid(pos) {
		return false
	}
	// Check if the new position is adjacent to the old position
	if (pos.X+1 == old.X && pos.Y == old.Y) || (pos.X-1 == old.X && pos.Y == old.Y) ||
		(pos.X == old.X && pos.Y+1 == old.Y) || (pos.X == old.X && pos.Y-1 == old.Y) {
		return (*m)[pos.X][pos.Y] == "empty"
	}
	return false
}

// PowerUps is a predefined list of available power-ups.
var PowerUps = []string{"flash", "fire", "lindworm"}

// GeneratePowerUps randomly places power-ups on the map inside "block" cells.
func (m *Map) GeneratePowerUps() map[Position]string {
	powers := map[Position]string{}
	allblocks := []*Position{}

	// Find all block cells where power-ups can be placed
	for i, row := range *m {
		for j, cell := range row {
			if cell == "block" {
				allblocks = append(allblocks, &Position{X: i, Y: j})
			}
		}
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < 10; i++ {
		if len(allblocks) == 0 {
			break
		}
		idx := r.Intn(len(allblocks)) // Randomly select a block
		pos := allblocks[idx]
		power := PowerUps[r.Intn(len(PowerUps))] // Randomly select a power-up
		powers[*pos] = power
		allblocks = append(allblocks[:idx], allblocks[idx+1:]...) // Remove used block
	}
	return powers
}

// IsGameOver checks if the game is over by determining if there are no remaining "block" cells on the map.
func (m *Map) IsGameOver() bool {
	for _, row := range *m {
		for _, cell := range row {
			if cell == "block" {
				return false
			}
		}
	}
	return true
}
