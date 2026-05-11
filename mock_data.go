package main

var players = []Player {
	{PlayerId: "001", Name: "Saitama"},
	{PlayerId: "002", Name: "Karaguro"},
	{PlayerId: "003", Name: "Uchiha"},
	{PlayerId: "004", Name: "Niejo"},
	{PlayerId: "005", Name: "Fsdiaz"},
}

var matches = []Match {
	{matchId: "001", datePlayed: "20260101"},
	{matchId: "002", datePlayed: "20260202"},
	{matchId: "003", datePlayed: "20260303"},
	{matchId: "004", datePlayed: "20260404"},
}

var matchResults = []MatchResult {
	// game 1
	{matchId: "001", playerId: "001", alias: "", corporation: "Credicor", placement: 1, victoryPoints: 90, credits: 100, gamePoints: 12},
	{matchId: "001", playerId: "002", alias: "", corporation: "Ecoline", placement: 2, victoryPoints: 80, credits: 90, gamePoints: 9},
	{matchId: "001", playerId: "003", alias: "", corporation: "Helion", placement: 3, victoryPoints: 75, credits: 80, gamePoints: 6},
	{matchId: "001", playerId: "004", alias: "", corporation: "Mining Guild", placement: 4, victoryPoints: 70, credits: 70, gamePoints: 3},
	{matchId: "001", playerId: "005", alias: "", corporation: "Interplanetary Cinematics", placement: 5, victoryPoints: 65, credits: 60, gamePoints: 0},
	// game 2
	{matchId: "002", playerId: "001", alias: "Saritama", corporation: "Inventrix", placement: 4, victoryPoints: 55, credits: 80, gamePoints: 3},
	{matchId: "002", playerId: "002", alias: "Koniburo", corporation: "Phobolog", placement: 3, victoryPoints: 65, credits: 100, gamePoints: 6},
	{matchId: "002", playerId: "003", alias: "Milo", corporation: "Tharsis Republic", placement: 1, victoryPoints: 100, credits: 54, gamePoints: 12},
	{matchId: "002", playerId: "004", alias: "bbyryu", corporation: "Thorgate", placement: 2, victoryPoints: 100, credits: 32, gamePoints: 9},
	{matchId: "002", playerId: "005", alias: "dlu", corporation: "United Nations Mars Initiative", placement: 5, victoryPoints: 50, credits: 200, gamePoints: 0},
	// game 3
	{matchId: "003", playerId: "001", alias: "", corporation: "Teractor", placement: 5, victoryPoints: 48, credits: 40, gamePoints: 0},
	{matchId: "003", playerId: "002", alias: "", corporation: "Saturn Systems", placement: 3, victoryPoints: 78, credits: 15, gamePoints: 6},
	{matchId: "003", playerId: "003", alias: "Miloca", corporation: "Credicor", placement: 4, victoryPoints: 55, credits: 110, gamePoints: 3},
	{matchId: "003", playerId: "004", alias: "Wilsin", corporation: "Ecoline", placement: 2, victoryPoints: 85, credits: 48, gamePoints: 9},
	{matchId: "003", playerId: "005", alias: "", corporation: "Point Luna", placement: 1, victoryPoints: 88, credits: 87, gamePoints: 12},
	// game 4
	{matchId: "004", playerId: "001", alias: "", corporation: "Valley Trust", placement: 4, victoryPoints: 70, credits: 16, gamePoints: 3},
	{matchId: "004", playerId: "002", alias: "", corporation: "Vitor", placement: 5, victoryPoints: 65, credits: 66, gamePoints: 0},
	{matchId: "004", playerId: "003", alias: "", corporation: "Phobolog", placement: 1, victoryPoints: 93, credits: 70, gamePoints: 12},
	{matchId: "004", playerId: "004", alias: "", corporation: "Thorgate", placement: 2, victoryPoints: 90, credits: 94, gamePoints: 9},
	{matchId: "004", playerId: "005", alias: "", corporation: "Ecoline", placement: 3, victoryPoints: 86, credits: 10, gamePoints: 6},
}