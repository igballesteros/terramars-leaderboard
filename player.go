package main

import (
	"cmp"
	"log"
)

type Player struct {
	PlayerId string
	Name     string
}

func buildPlayerMap(players []Player) map[string]Player {
	playerMap := make(map[string]Player)

	for _, player := range players {
		playerMap[player.PlayerId] = player
	}

	return playerMap
}

// playerName returns the registered name for playerId. Players who are not
// registered (e.g. one-off guests) fall back to the alias, then to their id.
func playerName(playerMap map[string]Player, playerId string, alias string) string {
	if player, ok := playerMap[playerId]; ok {
		return player.Name
	}

	log.Printf("player id %s is not registered", playerId)
	return cmp.Or(alias, "Player "+playerId)
}
