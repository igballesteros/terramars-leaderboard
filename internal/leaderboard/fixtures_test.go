package leaderboard

// Test fixtures: a copy of the mock data, owned by the tests so they keep
// working when the store changes (and to avoid an import cycle with store).

var players = []Player{
	{ID: "001", Name: "Saitama"},
	{ID: "002", Name: "Karaguro"},
	{ID: "003", Name: "Uchiha"},
	{ID: "004", Name: "Niejo"},
	{ID: "005", Name: "Fsdiaz"},
}

var matches = []Match{
	{ID: "001", DatePlayed: "20260101"},
	{ID: "002", DatePlayed: "20260202"},
	{ID: "003", DatePlayed: "20260303"},
	{ID: "004", DatePlayed: "20260404"},
}

var matchResults = []MatchResult{
	// game 1
	{MatchID: "001", PlayerID: "001", Alias: "", Corporation: "Credicor", Placement: 1, VictoryPoints: 90, Credits: 100, GamePoints: 12},
	{MatchID: "001", PlayerID: "002", Alias: "", Corporation: "Ecoline", Placement: 2, VictoryPoints: 80, Credits: 90, GamePoints: 9},
	{MatchID: "001", PlayerID: "003", Alias: "", Corporation: "Helion", Placement: 3, VictoryPoints: 75, Credits: 80, GamePoints: 6},
	{MatchID: "001", PlayerID: "004", Alias: "", Corporation: "Mining Guild", Placement: 4, VictoryPoints: 70, Credits: 70, GamePoints: 3},
	{MatchID: "001", PlayerID: "005", Alias: "", Corporation: "Interplanetary Cinematics", Placement: 5, VictoryPoints: 65, Credits: 60, GamePoints: 0},
	// game 2
	{MatchID: "002", PlayerID: "001", Alias: "Saritama", Corporation: "Inventrix", Placement: 4, VictoryPoints: 55, Credits: 80, GamePoints: 3},
	{MatchID: "002", PlayerID: "002", Alias: "Koniburo", Corporation: "Phobolog", Placement: 3, VictoryPoints: 65, Credits: 100, GamePoints: 6},
	{MatchID: "002", PlayerID: "003", Alias: "Milo", Corporation: "Tharsis Republic", Placement: 1, VictoryPoints: 100, Credits: 54, GamePoints: 12},
	{MatchID: "002", PlayerID: "004", Alias: "bbyryu", Corporation: "Thorgate", Placement: 2, VictoryPoints: 100, Credits: 32, GamePoints: 9},
	{MatchID: "002", PlayerID: "005", Alias: "dlu", Corporation: "United Nations Mars Initiative", Placement: 5, VictoryPoints: 50, Credits: 200, GamePoints: 0},
	// game 3
	{MatchID: "003", PlayerID: "001", Alias: "", Corporation: "Teractor", Placement: 5, VictoryPoints: 48, Credits: 40, GamePoints: 0},
	{MatchID: "003", PlayerID: "002", Alias: "", Corporation: "Saturn Systems", Placement: 3, VictoryPoints: 78, Credits: 15, GamePoints: 6},
	{MatchID: "003", PlayerID: "003", Alias: "Miloca", Corporation: "Credicor", Placement: 4, VictoryPoints: 55, Credits: 110, GamePoints: 3},
	{MatchID: "003", PlayerID: "004", Alias: "Wilsin", Corporation: "Ecoline", Placement: 2, VictoryPoints: 85, Credits: 48, GamePoints: 9},
	{MatchID: "003", PlayerID: "005", Alias: "", Corporation: "Point Luna", Placement: 1, VictoryPoints: 88, Credits: 87, GamePoints: 12},
	// game 4
	{MatchID: "004", PlayerID: "001", Alias: "", Corporation: "Valley Trust", Placement: 4, VictoryPoints: 70, Credits: 16, GamePoints: 3},
	{MatchID: "004", PlayerID: "002", Alias: "", Corporation: "Vitor", Placement: 5, VictoryPoints: 65, Credits: 66, GamePoints: 0},
	{MatchID: "004", PlayerID: "003", Alias: "", Corporation: "Phobolog", Placement: 1, VictoryPoints: 93, Credits: 70, GamePoints: 12},
	{MatchID: "004", PlayerID: "004", Alias: "", Corporation: "Thorgate", Placement: 2, VictoryPoints: 90, Credits: 94, GamePoints: 9},
	{MatchID: "004", PlayerID: "005", Alias: "", Corporation: "Ecoline", Placement: 3, VictoryPoints: 86, Credits: 10, GamePoints: 6},
}
