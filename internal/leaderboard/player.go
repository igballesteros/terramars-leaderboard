package leaderboard

import (
	"cmp"
	"fmt"
	"log"
)

type Player struct {
	ID   int64
	Name string
}

func buildPlayerMap(players []Player) map[int64]Player {
	playerMap := make(map[int64]Player)

	for _, player := range players {
		playerMap[player.ID] = player
	}

	return playerMap
}

// playerName returns the registered name for playerID. Players who are not
// registered (e.g. one-off guests) fall back to the alias, then to their id.
func playerName(playerMap map[int64]Player, playerID int64, alias string) string {
	if player, ok := playerMap[playerID]; ok {
		return player.Name
	}

	log.Printf("player id %d is not registered", playerID)
	return cmp.Or(alias, fmt.Sprintf("Player %d", playerID))
}
