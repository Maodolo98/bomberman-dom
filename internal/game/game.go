package game

import (
	"math/rand"
	"time"
)


type Bomb struct {
	Position Position
	Range    int
	IsActive bool
	Timer    int
}

type PowerUp struct {
	Type     string
	Effect   func(*Player)
	Position Position // Assign Position property to PowerUp
}

type GameState struct {
	Players  []Player
	Bombs    []Bomb
	PowerUps []PowerUp
	Map      [][]int
}

var gameState GameState

// StartGame initialise le jeu, génère la carte et place les joueurs aux coins
func StartGame() {
    gameState = GameState{
        Players:  make([]Player, 4),
        Bombs:    []Bomb{},
        PowerUps: []PowerUp{},
        Map:      GenerateMap(), // Now using the dynamic GenerateMap from map.go
    }

    // Placer les joueurs dans les coins en utilisant PlacePlayerAtStart
    gameState.Players[0] = CreatePlayer("Player1", Position{0, 0})
    PlacePlayerAtStart(&gameState.Players[0], gameState.Map)

    gameState.Players[1] = CreatePlayer("Player2", Position{0, len(gameState.Map[0]) - 1})
    PlacePlayerAtStart(&gameState.Players[1], gameState.Map)

    gameState.Players[2] = CreatePlayer("Player3", Position{len(gameState.Map) - 1, 0})
    PlacePlayerAtStart(&gameState.Players[2], gameState.Map)

    gameState.Players[3] = CreatePlayer("Player4", Position{len(gameState.Map) - 1, len(gameState.Map[0]) - 1})
    PlacePlayerAtStart(&gameState.Players[3], gameState.Map)
}

// Fonction principale qui exécute la boucle du jeu
func GameLoop() {
	ticker := time.NewTicker(time.Second / 60) // 60 FPS
	for range ticker.C {
		UpdateGameState()
		// Synchroniser l'état avec les clients via WebSocket
		// BroadcastGameState(gameState)
	}
}

// Met à jour l'état du jeu
func UpdateGameState() {
	// Gérer les bombes et les explosions
	for i := 0; i < len(gameState.Bombs); i++ {
		bomb := &gameState.Bombs[i]
		bomb.Timer--
		if bomb.Timer <= 0 {
			HandleBombExplosion(*bomb)
			gameState.Bombs = append(gameState.Bombs[:i], gameState.Bombs[i+1:]...)
		}
	}

	// Vérifier les collisions entre joueurs et power-ups
	for i, player := range gameState.Players {
		CheckCollisions(&player)
		gameState.Players[i] = player
	}
}

// Vérifie les collisions entre les joueurs et les objets
func CheckCollisions(player *Player) {
	for _, bomb := range gameState.Bombs {
		if bomb.Position == player.Position {
			ReducePlayerLife(player) // Use the ReducePlayerLife from player.go
		}
	}

	for i, powerUp := range gameState.PowerUps {
		if powerUp.Position == player.Position {
			ApplyPowerUp(player, powerUp)
			// Supprimer le power-up après qu'il a été ramassé
			gameState.PowerUps = append(gameState.PowerUps[:i], gameState.PowerUps[i+1:]...)
		}
	}
}

// Gère la logique pour poser une bombe
func HandleBombPlacement(player *Player) {
	if player.BombCapacity > 0 {
		bomb := Bomb{
			Position: player.Position,
			Range:    2,   // Par défaut, la portée de la bombe est de 2 blocs
			Timer:    180, // 3 secondes avant explosion (60 FPS)
			IsActive: true,
		}
		gameState.Bombs = append(gameState.Bombs, bomb)
		player.BombCapacity--
	}
}

// Gère l'explosion d'une bombe
func HandleBombExplosion(bomb Bomb) {
	for i := 0; i < bomb.Range; i++ {
		// Détruire les blocs dans les quatre directions
		DestroyBlock(bomb.Position.X+i, bomb.Position.Y)
		DestroyBlock(bomb.Position.X-i, bomb.Position.Y)
		DestroyBlock(bomb.Position.X, bomb.Position.Y+i)
		DestroyBlock(bomb.Position.X, bomb.Position.Y-i)
	}

	// Générer des power-ups aux endroits des blocs détruits
	if rand.Float64() < 0.3 { // 30% de chance de générer un power-up
		GeneratePowerUp(bomb.Position)
	}
}

// Génère un power-up aléatoire
func GeneratePowerUp(position Position) {
	types := []string{"Bomb", "Flame", "Speed"}
	rand.Seed(time.Now().UnixNano())
	chosenType := types[rand.Intn(len(types))]

	powerUp := PowerUp{
		Type:     chosenType,
		Position: position, // Assign the position of the destroyed block
		Effect: func(player *Player) {
			switch chosenType {
			case "Bomb":
				player.BombCapacity++
			case "Flame":
				// Augmenter la portée des bombes du joueur
			case "Speed":
				player.Speed += 0.5
			}
		},
	}

	gameState.PowerUps = append(gameState.PowerUps, powerUp)
}

// Applique un power-up à un joueur
func ApplyPowerUp(player *Player, powerUp PowerUp) {
	powerUp.Effect(player)
}

// Détruit un bloc à une position spécifique (exemple simplifié)
func DestroyBlock(x, y int) {
	if gameState.Map[x][y] == 1 { // Si c'est un bloc destructible
		gameState.Map[x][y] = 0 // Détruit le bloc
	}
}


