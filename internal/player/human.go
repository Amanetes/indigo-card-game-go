package player

import (
	"IndigoCardGame/internal/card"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/fatih/color"
)

type Human struct {
	name     string
	hand     *Hand
	wonCards []card.Card
	score    int
}

func (h *Human) WonCards() []card.Card {
	return h.wonCards
}

func (h *Human) Score() int {
	return h.score
}

func (h *Human) Name() string {
	return h.name
}

func (h *Human) AddWonCards(cards []card.Card) {
	h.wonCards = append(h.wonCards, cards...)
}

func (h *Human) TakeCard(c card.Card) {
	h.hand.Add(c)
}

func (h *Human) RemoveCardAt(i int) (card.Card, bool) {
	return h.hand.RemoveAt(i)
}

func (h *Human) AddPoints(cards []card.Card) {
	var pts int

	for _, c := range cards {
		if c.IsValuable() {
			pts++
		}
	}

	h.score += pts
}

func (h *Human) PlayCard(_ *card.Card) card.Card {
	fmt.Printf("Cards in hand: %s\n", h.ShowHand())

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf("Choose a card to play (1-6): ")

		input, _ := reader.ReadString('\n')

		input = strings.TrimSpace(strings.ToLower(input))

		if input == "exit" || input == "q" {
			color.Red("Game over!")
			os.Exit(0)
		}

		pos, err := strconv.Atoi(input)
		if err != nil || pos < 1 || pos > h.hand.Size() {
			fmt.Printf("Please, enter a number between 1 and %d.\n", h.hand.Size())
			continue
		}

		c, ok := h.RemoveCardAt(pos - 1)
		if !ok {
			fmt.Println("Something went wrong, try again.")
			continue
		}

		color.Blue("You played %s\n", c)
		return c
	}
}

func (h *Human) IsHandEmpty() bool {
	return h.hand.IsEmpty()
}

func NewHuman(name string) *Human {
	return &Human{
		name: name,
		hand: NewHand(),
	}
}

func (h *Human) ShowHand() string {
	return h.hand.Show()
}

func (h *Human) AddBonus(pts int) {
	h.score += pts
}
