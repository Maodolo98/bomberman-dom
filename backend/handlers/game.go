package handlers

import (
	"bomberman/config"
	"bomberman/models"
	"bomberman/utils"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var (
	Upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return r.URL.Path == "/gamesocket"
		},
	}
)

// Game function upgrades an HTTP connection to a WebSocket and handles incoming requests
// from clients such as joining a game, checking the state of the game, and initiating gameplay.
func Game(w http.ResponseWriter, r *http.Request) {
	// Upgrade the HTTP connection to a WebSocket connection
	conn, err := Upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Failed to upgrade connection: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Infinite loop to continuously listen for incoming requests from the WebSocket connection
	for {
		req := &models.Request{}

		// Read and parse the incoming request as JSON
		if err := conn.ReadJSON(req); err != nil {
			err = conn.WriteJSON(map[string]string{"error": "Failed to read message"})
			if err != nil {
				http.Error(w, "Failed to write message: "+err.Error(), http.StatusInternalServerError)
				return
			}
			continue
		}

		// If the request is to join a game
		if req.Type == models.Join {

			// Validate that a nickname is provided
			if strings.TrimSpace(req.Nickname) == "" {
				err := conn.WriteJSON(map[string]string{"error": "Nickname is required"})
				if err != nil {
					http.Error(w, "Failed to write message: "+err.Error(), http.StatusInternalServerError)
					return
				}
				continue
			}

			is_InTeam := false
			id := uuid.UUID{}

			// Iterate over existing teams to find one in the "Waiting" state for the player to join
			config.Engine.Range(func(key uuid.UUID, team *models.Team) bool {
				if team.State == models.Waiting {
					// Create a new player and add them to the team
					newPlayer := models.NewPlayer(req.Nickname, &models.Position{}, team, conn)
					team.AddPlayer(newPlayer)

					// Create and broadcast a response about the new player joining the team
					response := &models.Response{}
					response.FromTeam(team, models.Join)
					response.FromPlayer(newPlayer)
					team.Broadcast(response)

					is_InTeam = true
					id = team.ID
					return false
				}
				return true
			})

			// If no available team was found, create a new team
			if !is_InTeam {
				team := models.NewTeam(fmt.Sprintf("Team %d", config.Engine.Size()+1), models.MaxPlayers)
				newPlayer := models.NewPlayer(req.Nickname, &models.Position{}, team, conn)
				team.AddPlayer(newPlayer)

				response := &models.Response{}
				response.FromTeam(team, models.Join)
				response.FromPlayer(newPlayer)
				team.Broadcast(response)

				id = team.ID
				config.Engine.Add(team.ID, team)
			}
			currentTeam := config.Engine.Get(id)

			// Start the game when enough players join the team
			if currentTeam != nil {
				if len(currentTeam.Players) == 2 {
					go PlayGame(currentTeam)
				} else if len(currentTeam.Players) == models.MaxPlayers {
					go func(team *models.Team) {
						team.State = models.TeamPlaying
						team.GameMap = models.NewMap(config.MapSize)

						resp := new(models.Response)
						resp.FromTeam(team, models.ReqType(models.TeamPlaying))
						team.GameMap.GenerateGameTerrain(len(team.Players))

						team.Broadcast(resp)
						StartGame(team)

						// Cancel the long-running action
						team.Cancel()
					}(currentTeam)
				}
			}
			config.Engine.Add(id, currentTeam)
		} else if req.Type == models.CheckState {
			// Check the current state of the team
			team := config.Engine.Get(req.TeamId)
			if team == nil {
				err := conn.WriteJSON(map[string]string{"error": "Team not found"})
				if err != nil {
					return
				}
				return
			}

			player := team.GetPlayer(req.PlayerId)

			// Set the team state to finished if the player is not found or is dead
			if player == nil || player.IsDead() {
				team.State = models.Finished
			}

			// Send back the team's current state as a response
			resp := new(models.Response)
			resp.FromTeam(team, models.CheckState)

			err := conn.WriteJSON(resp)
			if err != nil {
				return
			}
		} else {
			// Handle gameplay requests like move, place bomb, or chat
			GamePlay(req, conn)
		}
	}
}

// GamePlay handles in-game actions such as moving a player, placing bombs, or sending messages in the chat.
func GamePlay(req *models.Request, conn *websocket.Conn) {
	team := config.Engine.Get(req.TeamId)
	if team == nil {
		err := conn.WriteJSON(map[string]string{"error": "Team not found"})
		if err != nil {
			return
		}
		return
	}

	// Ensure that the game has started before allowing actions
	// if team.State != models.TeamPlaying {
	// 	err := conn.WriteJSON(map[string]string{"error": "Game not started or already finished"})
	// 	if err != nil {
	// 		return
	// 	}
	// 	return
	// }

	// Find the player who sent the request
	player := team.GetPlayer(req.PlayerId)
	if player == nil {
		err := conn.WriteJSON(map[string]string{"error": "Player not found"})
		if err != nil {
			return
		}
		return
	}

	// Handle different types of gameplay requests (e.g., move, place bomb, chat)
	switch req.Type {
	case models.Move:
		// Handle player movement
		if !team.Start {
			err := conn.WriteJSON(map[string]string{"error": "Game not started"})
			if err != nil {
				return
			}
			return
		}
		utils.Move(req, conn, team, player)
	case models.PlaceBomb:
		// Handle placing a bomb
		if !team.Start {
			err := conn.WriteJSON(map[string]string{"error": "Game not started"})
			if err != nil {
				return
			}
			return
		}
		utils.PlaceBomb(req, conn, team, player)
	case models.Chat:
		// Handle player chat
		log.Println("Chat")
		utils.Chat(req, conn, team, player)
	default:
		// Handle invalid request types
		if conn != nil {
			err := conn.WriteJSON(map[string]string{"error": "Invalid request type"})
			if err != nil {
				return
			}
			return
		}
	}
}

// StartGame function starts the game after a 10-second delay, initializes player positions,
// and sends a response to all players about the game start.
func StartGame(team *models.Team) {
	go func() {
		time.Sleep(10 * time.Second)

		team.StartGame()

		// Generate starting positions for players and update their positions
		positions := team.GameMap.GenerateStartingAreas(team.Players)
		for i, player := range team.Players {
			player.Position.Update(positions[i].X, positions[i].Y)

			resp := new(models.Response)
			resp.FromPlayer(player)
			resp.FromPosition(player.Position.X, player.Position.Y)
			resp.FromTeam(team, models.StartGame)

			team.AddPlayer(player)
			team.Broadcast(resp)
		}

		config.Engine.Update(team.ID, team)
	}()
}

// PlayGame function waits for 20 seconds before starting the game.
// It generates the game map, updates the team state, and broadcasts the state to all players.
func PlayGame(team *models.Team) {
	select {
	case <-time.After(20 * time.Second):
		// Change the team's state to "TeamPlaying" and generate the game map
		team.State = models.TeamPlaying
		team.GameMap = models.NewMap(config.MapSize)

		resp := new(models.Response)
		resp.FromTeam(team, models.ReqType(models.TeamPlaying))
		team.GameMap.GenerateGameTerrain(len(team.Players))

		team.Broadcast(resp)
		StartGame(team)
	case <-team.Ctx.Done():
		// Exit if the context is canceled (e.g., game ended)
		return
	}
}
