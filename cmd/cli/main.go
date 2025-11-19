package main

import (
	"flag"
	"fmt"
	"github.com/marosiak/aoe4-analytics-cli/lib/aoe4world"
)

type winnerPlayerName string
type loserPlayerName string
type winsCount int

func main() {
	profileUrl := flag.String("profile", "https://aoe4world.com/players/23998453-Lil_Wojltyla/games?page=1", "Profile URL")
	cookieVal := flag.String("cookie", "", "_aoe4world_session cookie value")
	numbersOfWinsToOmit := flag.Int("omit_if_wins_below", 1, "Omit reporting wins below this number")
	flag.Parse()

	cfg := aoe4world.DefaultConfig()
	cfg.Aoe4WorldSessionCookie = *cookieVal
	aoe4 := aoe4world.New(cfg)

	skipCookie := *cookieVal == ""
	matchResults, err := aoe4.GetMatchResults(*profileUrl, skipCookie)
	if err != nil {
		panic(err)
	}

	// TODO: refactor into domain package
	theMap := make(map[winnerPlayerName]map[loserPlayerName]winsCount)
	for _, matchResult := range matchResults {
		winnerStats, ok := theMap[winnerPlayerName(matchResult.Winner.Name)]
		if !ok {
			// First time we see this winner
			winnerStats = make(map[loserPlayerName]winsCount)
			winnerStats[loserPlayerName(matchResult.Loser.Name)] = 1
			theMap[winnerPlayerName(matchResult.Winner.Name)] = winnerStats
			continue
		}

		// We have seen this winner before
		if _, ok := winnerStats[loserPlayerName(matchResult.Loser.Name)]; !ok {
			// First time we see this loser for this winner
			winnerStats[loserPlayerName(matchResult.Loser.Name)] = 1
		} else {
			// We have seen this loser for this winner before
			winnerStats[loserPlayerName(matchResult.Loser.Name)] += 1
		}
		theMap[winnerPlayerName(matchResult.Winner.Name)] = winnerStats
	}
	fmt.Printf("Found %d match results\n", len(matchResults))
	for winner, loserStats := range theMap {
		for loser, wins := range loserStats {
			if int(wins) < *numbersOfWinsToOmit {
				continue
			}
			if wins > 1 {
				fmt.Printf("%s won %d times against %s\n", winner, wins, loser)
			} else {
				fmt.Printf("%s won %d time against %s\n", winner, wins, loser)
			}
		}
	}

}
