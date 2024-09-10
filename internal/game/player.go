package game

// Position définit la structure pour la position d'un joueur sur la carte
type Position struct {
    X int
    Y int
}

// Player représente un joueur avec ses attributs
type Player struct {
    Username     string
    Lives        int
    Speed        float64
    BombCapacity int
    Position     Position
    IsGhost      bool // Indicateur pour savoir si le joueur est un fantôme
}

// Define the possible actions a player can take
type PlayerAction struct {
    PlayerID string  // The ID or username of the player performing the action
    Action   string  // The type of action (e.g., "move", "place_bomb")
    Direction string // The direction of movement ("up", "down", "left", "right") for movement actions
    BombPosition Position // The position where the player wants to place the bomb (if applicable)
}


// CreatePlayer crée un nouveau joueur avec des paramètres de base
func CreatePlayer(username string, startPosition Position) Player {
    return Player{
        Username:     username,
        Lives:        3,         // Le joueur commence avec 3 vies
        Speed:        1.0,       // Vitesse de déplacement normale
        BombCapacity: 1,         // Le joueur peut poser 1 bombe au départ
        Position:     startPosition,
        IsGhost:      false,     // Pas un fantôme au départ
    }
}

// MovePlayer gère le déplacement du joueur dans une direction donnée
func MovePlayer(player *Player, direction string, gameMap [][]int) {
    switch direction {
    case "up":
        if IsPositionFree(Position{player.Position.X, player.Position.Y - 1}, gameMap) {
            player.Position.Y -= 1
        }
    case "down":
        if IsPositionFree(Position{player.Position.X, player.Position.Y + 1}, gameMap) {
            player.Position.Y += 1
        }
    case "left":
        if IsPositionFree(Position{player.Position.X - 1, player.Position.Y}, gameMap) {
            player.Position.X -= 1
        }
    case "right":
        if IsPositionFree(Position{player.Position.X + 1, player.Position.Y}, gameMap) {
            player.Position.X += 1
        }
    }
}

// ReducePlayerLife réduit la vie du joueur après avoir été touché par une explosion
func ReducePlayerLife(player *Player) {
    if player.Lives > 0 {
        player.Lives -= 1
        if player.Lives == 0 {
            player.IsGhost = true // Le joueur devient un fantôme s'il n'a plus de vies
        }
    }
}

// IsPlayerAlive vérifie si un joueur a encore des vies après une explosion
func IsPlayerAlive(player *Player) bool {
    return player.Lives > 0
}

// RespawnPlayer permet de faire réapparaître un joueur sous forme de fantôme
// Optionnel : si le joueur est un fantôme, il peut être ressuscité
func RespawnPlayer(player *Player) {
    if player.IsGhost {
        // Réapparition en tant que fantôme (ou d'une autre manière selon les règles de votre jeu)
        player.IsGhost = false
        player.Lives = 1 // Donne une vie si le joueur est ressuscité
    }
}

// IsPositionFree vérifie si une position est libre sur la carte
func IsPositionFree(position Position, gameMap [][]int) bool {
    // Supposons que 0 dans gameMap signifie que la case est libre, et 1 signifie un mur ou un obstacle
    if position.X >= 0 && position.X < len(gameMap) && position.Y >= 0 && position.Y < len(gameMap[0]) {
        return gameMap[position.X][position.Y] == 0
    }
    return false
}


