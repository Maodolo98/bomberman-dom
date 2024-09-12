package models

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Player struct {
	sync.RWMutex
	ID             uuid.UUID `json:"id"`
	MapId          int       `json:"mapId"`
	Avatar         string    `json:"avatar"`
	Nickname       string    `json:"nickname"`
	Position       *Position `json:"position"`
	Life           int       `json:"life"`
	Team           *Team     `json:"team"`
	Conn           *websocket.Conn
	Powers         string
	LastBombPlaced time.Time
}

type Bomb struct {
	Position Position   `json:"position"`
	Timer    int        `json:"timer"`
	Power    string     `json:"power"`
	Exploded bool       `json:"exploded"`
	Impact   []Position `json:"impact"`
}


func NewPlayer(nickname string, position *Position, team *Team, conn *websocket.Conn) *Player {
	return &Player{
		ID:             uuid.New(),
		Nickname:       nickname,
		Position:       position,
		Team:           team,
		Conn:           conn,
		LastBombPlaced: time.Now().Add(-4 * time.Second),
		Life:           3,
		Avatar:         Avatars[len(team.Players)],
		Powers:         "",
	}
}

// Send sends a response to the player's WebSocket connection if it's not nil.
func (p *Player) Send(response *Response) {
	if p.Conn == nil {
		return
	}
	p.Conn.WriteJSON(response) // Sends the JSON response to the player.
}

// SetPosition updates the player's position in a thread-safe manner using a lock.
func (p *Player) SetPosition(position *Position) {
	p.Lock()                // Acquires the lock to ensure safe concurrent access.
	defer p.Unlock()         // Releases the lock after updating the position.
	p.Position = position    // Updates the player's position.
}

// SetTeam assigns the player to a team in a thread-safe manner using a lock.
func (p *Player) SetTeam(team *Team) {
	p.Lock()                // Acquires the lock to ensure safe concurrent access.
	defer p.Unlock()         // Releases the lock after updating the team.
	p.Team = team            // Updates the player's team.
}

// LifeDown reduces the player's life by 1 in a thread-safe manner and returns true if the player is dead.
func (p *Player) LifeDown() bool {
	p.Lock()                // Acquires the lock to ensure safe concurrent access.
	defer p.Unlock()         // Releases the lock after updating the player's life.
	if p.Life > 0 {
		p.Life = p.Life - 1  // Decrements the player's life by 1.
	}
	return p.Life == 0       // Returns true if the player's life has reached 0.
}

// IsDead checks if the player's life is 0 in a thread-safe manner and returns true if the player is dead.
func (p *Player) IsDead() bool {
	p.RLock()               // Acquires a read lock for concurrent access.
	defer p.RUnlock()        // Releases the lock after checking the player's life.
	return p.Life == 0       // Returns true if the player's life is 0 (i.e., the player is dead).
}

// NewBomb initializes a new bomb at the given (x, y) position with the specified power and default timer.
func (b *Bomb) NewBomb(x, y int, power string) {
	b.Position = Position{X: x, Y: y}  // Sets the bomb's position.
	b.Exploded = false                 // Marks the bomb as not exploded.
	b.Timer = 3                        // Sets the bomb's timer to 3 seconds.
	b.Power = power                    // Sets the bomb's power.
	b.Impact = []Position{}            // Initializes an empty slice for storing bomb impact positions.
}

// Explode handles the bomb explosion, updating the game map, and returns a list of dead players.
func (b *Bomb) Explode(team *Team) []string {
	gameMap := team.GameMap
	b.Timer = 0
	b.Exploded = true                  // Marks the bomb as exploded.
	deadPlayers := []string{}          // Stores the list of dead players.

	response := new(Response)
	response.FromTeam(team, BombExploded) // Creates a response for the bomb explosion.

	// Handles explosion at the bomb's position and nearby cells.
	cell := (*gameMap)[b.Position.X][b.Position.Y]
	if cell != "wall" {
		(*gameMap)[b.Position.X][b.Position.Y] = "explode"
		if cell != "wall" && cell == "bomb" && cell != "empty" && cell != "explode" && cell != "block" &&
			cell != PowerUps[0] && cell != PowerUps[1] && cell != PowerUps[2] {
			deadPlayers = append(deadPlayers, cell) // Adds player if killed by explosion.
		}
		response.FromImpact(b.Position.X, b.Position.Y) // Logs explosion impact.
	}

	// Check and handle explosions in adjacent cells.
	if b.Position.X+1 < len(*gameMap) {
		cell = (*gameMap)[b.Position.X+1][b.Position.Y]
		if cell != "wall" {
			(*gameMap)[b.Position.X+1][b.Position.Y] = "explode"
			if cell != "wall" && cell != "bomb" && cell != "empty" && cell != "explode" && cell != "block" &&
				cell != PowerUps[0] && cell != PowerUps[1] && cell != PowerUps[2] {
				deadPlayers = append(deadPlayers, cell)
			}
			response.FromImpact(b.Position.X+1, b.Position.Y)
		}
	}

	if b.Position.X-1 >= 0 {
		cell = (*gameMap)[b.Position.X-1][b.Position.Y]
		if cell != "wall" {
			(*gameMap)[b.Position.X-1][b.Position.Y] = "explode"
			if cell != "wall" && cell != "bomb" && cell != "empty" && cell != "explode" && cell != "block" &&
				cell != PowerUps[0] && cell != PowerUps[1] && cell != PowerUps[2] {
				deadPlayers = append(deadPlayers, cell)
			}
			response.FromImpact(b.Position.X-1, b.Position.Y)
		}
	}

	if b.Position.Y+1 < len((*gameMap)[0]) {
		cell = (*gameMap)[b.Position.X][b.Position.Y+1]
		if cell != "wall" {
			(*gameMap)[b.Position.X][b.Position.Y+1] = "explode"
			if cell != "wall" && cell != "bomb" && cell != "empty" && cell != "explode" && cell != "block" &&
				cell != PowerUps[0] && cell != PowerUps[1] && cell != PowerUps[2] {
				deadPlayers = append(deadPlayers, cell)
			}
			response.FromImpact(b.Position.X, b.Position.Y+1)
		}
	}

	if b.Position.Y-1 >= 0 {
		cell = (*gameMap)[b.Position.X][b.Position.Y-1]
		if cell != "wall" {
			(*gameMap)[b.Position.X][b.Position.Y-1] = "explode"
			if cell != "wall" && cell != "bomb" && cell != "empty" && cell != "explode" && cell != "block" &&
				cell != PowerUps[0] && cell != PowerUps[1] && cell != PowerUps[2] {
				deadPlayers = append(deadPlayers, cell)
			}
			response.FromImpact(b.Position.X, b.Position.Y-1)
		}
	}

	// Handle extended explosion range for specific power-ups (e.g., fire power).
	if b.Power == PowerUps[1] {
		// Explode cells two units away in each direction.
		if b.Position.X+2 < len(*gameMap) {
			cell = (*gameMap)[b.Position.X+2][b.Position.Y]
			if cell != "wall" {
				(*gameMap)[b.Position.X+2][b.Position.Y] = "explode"
				if cell != "wall" && cell != "bomb" && cell != "empty" && cell != "explode" && cell != "block" &&
					cell != PowerUps[0] && cell != PowerUps[1] && cell != PowerUps[2] {
					deadPlayers = append(deadPlayers, cell)
				}
				response.FromImpact(b.Position.X+2, b.Position.Y)
			}
		}

		if b.Position.X-2 >= 0 {
			cell = (*gameMap)[b.Position.X-2][b.Position.Y]
			if cell != "wall" {
				(*gameMap)[b.Position.X-2][b.Position.Y] = "explode"
				if cell != "wall" && cell != "bomb" && cell != "empty" && cell != "explode" && cell != "block" &&
					cell != PowerUps[0] && cell != PowerUps[1] && cell != PowerUps[2] {
					deadPlayers = append(deadPlayers, cell)
				}
				response.FromImpact(b.Position.X-2, b.Position.Y)
			}
		}

		if b.Position.Y+2 < len((*gameMap)[0]) {
			cell = (*gameMap)[b.Position.X][b.Position.Y+2]
			if cell != "wall" {
				(*gameMap)[b.Position.X][b.Position.Y+2] = "explode"
				if cell != "wall" && cell != "bomb" && cell != "empty" && cell != "explode" && cell != "block" &&
					cell != PowerUps[0] && cell != PowerUps[1] && cell != PowerUps[2] {
					deadPlayers = append(deadPlayers, cell)
				}
				response.FromImpact(b.Position.X, b.Position.Y+2)
			}
		}

		if b.Position.Y-2 >= 0 {
			cell = (*gameMap)[b.Position.X][b.Position.Y-2]
			if cell != "wall" {
				(*gameMap)[b.Position.X][b.Position.Y-2] = "explode"
				if cell != "wall" && cell != "bomb" && cell != "empty" && cell != "explode" && cell != "block" &&
					cell != PowerUps[0] && cell != PowerUps[1] && cell != PowerUps[2] {
					deadPlayers = append(deadPlayers, cell)
				}
				response.FromImpact(b.Position.X, b.Position.Y-2)
			}
		}
	}

	b.Exploded = true   // Marks the bomb as exploded.
	team.Broadcast(response) // Broadcasts the explosion response to the team.

	return deadPlayers    // Returns the list of dead players.
}

// RemoveExplosion removes the explosion effects from the game map and restores any power-ups that were underneath.
func (b *Bomb) RemoveExplosion(team *Team) {
	gameMap := team.GameMap
	powers := team.Powers
	position := new(Position)
	powerFound := map[*Position]string{}
	resp := new(Response)
	resp.FromBomb(b.Position.X, b.Position.Y, b.Power)

	// Reset the bomb's position on the map to empty.
	(*gameMap)[b.Position.X][b.Position.Y] = "empty"
	resp.FromImpact(b.Position.X, b.Position.Y)

	// Restore any power-up that was under the bomb's original position.
	if power, ok := powers[b.Position]; ok {
		(*gameMap)[b.Position.X][b.Position.Y] = power
		position.Update(b.Position.X, b.Position.Y)
		powerFound[position] = power
	}

	// Handle adjacent cells in all directions.
	if b.Position.X+1 < len(*gameMap) && (*gameMap)[b.Position.X+1][b.Position.Y] != "wall" {
		(*gameMap)[b.Position.X+1][b.Position.Y] = "empty"
		resp.FromImpact(b.Position.X+1, b.Position.Y)
		if power, ok := powers[Position{X: b.Position.X + 1, Y: b.Position.Y}]; ok {
			(*gameMap)[b.Position.X+1][b.Position.Y] = power
			position.Update(b.Position.X+1, b.Position.Y)
			powerFound[position] = power
		}
	}

	if b.Position.X-1 >= 0 && (*gameMap)[b.Position.X-1][b.Position.Y] != "wall" {
		(*gameMap)[b.Position.X-1][b.Position.Y] = "empty"
		resp.FromImpact(b.Position.X-1, b.Position.Y)
		if power, ok := powers[Position{X: b.Position.X - 1, Y: b.Position.Y}]; ok {
			(*gameMap)[b.Position.X-1][b.Position.Y] = power
			position.Update(b.Position.X-1, b.Position.Y)
			powerFound[position] = power
		}
	}

	if b.Position.Y+1 < len((*gameMap)[0]) && (*gameMap)[b.Position.X][b.Position.Y+1] != "wall" {
		(*gameMap)[b.Position.X][b.Position.Y+1] = "empty"
		resp.FromImpact(b.Position.X, b.Position.Y+1)
		if power, ok := powers[Position{X: b.Position.X, Y: b.Position.Y + 1}]; ok {
			(*gameMap)[b.Position.X][b.Position.Y+1] = power
			position.Update(b.Position.X, b.Position.Y+1)
			powerFound[position] = power
		}
	}

	if b.Position.Y-1 >= 0 && (*gameMap)[b.Position.X][b.Position.Y-1] != "wall" {
		(*gameMap)[b.Position.X][b.Position.Y-1] = "empty"
		resp.FromImpact(b.Position.X, b.Position.Y-1)
		if power, ok := powers[Position{X: b.Position.X, Y: b.Position.Y - 1}]; ok {
			(*gameMap)[b.Position.X][b.Position.Y-1] = power
			position.Update(b.Position.X, b.Position.Y-1)
			powerFound[position] = power
		}
	}

	// Handle extended range of explosion for specific power-ups (e.g., fire power).
	if b.Power == PowerUps[1] {
		if b.Position.X+2 < len(*gameMap) && (*gameMap)[b.Position.X+2][b.Position.Y] != "wall" {
			(*gameMap)[b.Position.X+2][b.Position.Y] = "empty"
			resp.FromImpact(b.Position.X+2, b.Position.Y)
			if power, ok := powers[Position{X: b.Position.X + 2, Y: b.Position.Y}]; ok {
				(*gameMap)[b.Position.X+2][b.Position.Y] = power
				position.Update(b.Position.X+2, b.Position.Y)
				powerFound[position] = power
			}
		}

		if b.Position.X-2 >= 0 && (*gameMap)[b.Position.X-2][b.Position.Y] != "wall" {
			(*gameMap)[b.Position.X-2][b.Position.Y] = "empty"
			resp.FromImpact(b.Position.X-2, b.Position.Y)
			if power, ok := powers[Position{X: b.Position.X - 2, Y: b.Position.Y}]; ok {
				(*gameMap)[b.Position.X-2][b.Position.Y] = power
				position.Update(b.Position.X-2, b.Position.Y)
				powerFound[position] = power
			}
		}

		if b.Position.Y+2 < len((*gameMap)[0]) && (*gameMap)[b.Position.X][b.Position.Y+2] != "wall" {
			(*gameMap)[b.Position.X][b.Position.Y+2] = "empty"
			resp.FromImpact(b.Position.X, b.Position.Y+2)
			if power, ok := powers[Position{X: b.Position.X, Y: b.Position.Y + 2}]; ok {
				(*gameMap)[b.Position.X][b.Position.Y+2] = power
				position.Update(b.Position.X, b.Position.Y+2)
				powerFound[position] = power
			}
		}

		if b.Position.Y-2 >= 0 && (*gameMap)[b.Position.X][b.Position.Y-2] != "wall" {
			(*gameMap)[b.Position.X][b.Position.Y-2] = "empty"
			resp.FromImpact(b.Position.X, b.Position.Y-2)
			if power, ok := powers[Position{X: b.Position.X, Y: b.Position.Y - 2}]; ok {
				(*gameMap)[b.Position.X][b.Position.Y-2] = power
				position.Update(b.Position.X, b.Position.Y-2)
				powerFound[position] = power
			}
		}
	}

	// If any power-ups are found under exploded areas, broadcast them.
	if len(powerFound) > 0 {
		for position, power := range powerFound {
			resp.FromTeam(team, PowerFound)
			resp.FromPower(position.X, position.Y, power)
			team.Broadcast(resp)
		}
	}
}

