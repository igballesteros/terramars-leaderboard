package leaderboard

import (
	"cmp"
	"log"
)

type Player struct {
	ID   string
	Name string
}

func buildPlayerMap(players []Player) map[string]Player {
	playerMap := make(map[string]Player)

	for _, player := range players {
		playerMap[player.ID] = player
	}

	return playerMap
}

// playerName returns the registered name for playerID. Players who are not
// registered (e.g. one-off guests) fall back to the alias, then to their id.
func playerName(playerMap map[string]Player, playerID string, alias string) string {
	if player, ok := playerMap[playerID]; ok {
		return player.Name
	}

	log.Printf("player id %s is not registered", playerID)
	return cmp.Or(alias, "Player "+playerID)
}
