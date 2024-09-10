package game

import (
    "math/rand"
    "time"
)

// Define the types of power-ups
const (
    PowerUpBombCapacity = "BombCapacity"
    PowerUpSpeed        = "Speed"
)

// RandomizePowerUp détermine quel power-up (ou aucun) apparaît lorsqu'un bloc est détruit
func RandomizePowerUp(position Position) (PowerUp, bool) {
    rand.Seed(time.Now().UnixNano())
    powerUpChance := rand.Float64()

    // 30% chance to drop a power-up
    if powerUpChance <= 0.3 {
        powerUpTypes := []string{PowerUpBombCapacity, PowerUpSpeed}
        chosenType := powerUpTypes[rand.Intn(len(powerUpTypes))]

        // Create the power-up at the given position
        powerUp := PowerUp{
            Type:     chosenType,
            Position: position,
            Effect: func(player *Player) {
                switch chosenType {
                case PowerUpBombCapacity:
                    IncreaseBombCapacity(player)
                case PowerUpSpeed:
                    IncreaseSpeed(player)
                }
            },
        }
        return powerUp, true
    }
    return PowerUp{}, false // No power-up generated
}

// IncreaseBombCapacity augmente le nombre de bombes que le joueur peut poser
func IncreaseBombCapacity(player *Player) {
    player.BombCapacity++
}

// IncreaseSpeed augmente la vitesse de déplacement du joueur
func IncreaseSpeed(player *Player) {
    if player.Speed < 2.5 { // Cap speed to a reasonable level
        player.Speed += 0.2
    }
}
