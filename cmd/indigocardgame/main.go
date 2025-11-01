package main

import (
	"IndigoCardGame/internal/card"
	"IndigoCardGame/internal/game"
	"IndigoCardGame/internal/player"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	var userAnswer string

	for {
		fmt.Print("Play first? (yes/no): ")

		input, err := reader.ReadString('\n')

		if err != nil {
			fmt.Printf("error reading input: %v\n", err)
			continue
		}

		userAnswer = strings.TrimSpace(strings.ToLower(input))

		if userAnswer == "yes" || userAnswer == "y" || userAnswer == "no" || userAnswer == "n" {
			break
		}

		fmt.Println("Invalid input. Try again")
	}

	players := selectPlayers(userAnswer)

	deck := card.NewDeck()
	g := game.NewGame(deck, players)
	g.Start()
}

func selectPlayers(userAnswer string) []player.Player {
	human := player.NewHuman("Human")
	bot := player.NewComputer("Bot-505401")

	if userAnswer == "yes" || userAnswer == "y" {
		return []player.Player{human, bot}
	}

	return []player.Player{bot, human}
}
