package game

import (
	"IndigoCardGame/internal/card"
	"IndigoCardGame/internal/player"
	"fmt"

	"github.com/fatih/color"
)

type Game struct {
	deck        *card.Deck
	players     []player.Player
	discardPile *DiscardPile
	turn        int
	lastWinner  player.Player
}

const InitialCardsOnTable = 4
const HandSize = 6
const BonusPoints = 3

func (g *Game) Start() {
	g.Deal()

	for !g.IsOver() {
		if g.AllHandsEmpty() && !g.deck.IsEmpty() {
			g.DealToPlayers()
		}
		g.ShowTable()

		currentPlayer := g.CurrentPlayer()
		won := g.PlayTurn(currentPlayer)
		if won {
			g.ShowResults()
		}
		g.NextTurn()
	}

	g.AssignRemainingCards()
	g.AwardBonusPoints()
	g.ShowResults()
	color.Red("Game over!")
}

func NewGame(deck *card.Deck, players []player.Player) *Game {
	return &Game{
		deck:        deck,
		discardPile: NewDiscardPile(),
		players:     players,
	}
}

func (g *Game) AssignRemainingCards() {
	if g.discardPile.IsEmpty() {
		return
	}

	winner := g.lastWinner

	if winner == nil {
		winner = g.players[0]
	}

	leftover := g.discardPile.TakeAll()
	winner.AddWonCards(leftover)
	winner.AddPoints(leftover)
	g.discardPile.Clear()
}

func (g *Game) AwardBonusPoints() {
	maxCards := -1
	var winner player.Player

	for _, p := range g.players {
		count := len(p.WonCards())
		if count > maxCards {
			maxCards = count
			winner = p
		}
	}

	winner.AddBonus(BonusPoints)
}

func (g *Game) Deal() {
	g.deck.Shuffle()
	g.DealToTable()
	g.DealToPlayers()
}

func (g *Game) DealToTable() {
	for range InitialCardsOnTable {
		if c, ok := g.deck.Draw(); ok {
			g.discardPile.Add(c)
		}
	}

	fmt.Println("Initial cards on the table", g.discardPile)
}

func (g *Game) DealToPlayers() {
	for range HandSize {
		for _, p := range g.players {
			c, ok := g.deck.Draw()
			if !ok {
				return
			}
			p.TakeCard(c)
		}
	}
}

func (g *Game) IsOver() bool {
	if !g.deck.IsEmpty() {
		return false
	}

	for _, p := range g.players {
		if !p.IsHandEmpty() {
			return false
		}
	}

	return true
}

func (g *Game) CurrentPlayer() player.Player {
	return g.players[g.turn]
}

func (g *Game) NextTurn() {
	g.turn = (g.turn + 1) % len(g.players)
}

func (g *Game) ShowResults() {
	var (
		human    player.Player
		computer player.Player
	)

	for _, p := range g.players {
		switch p.(type) {
		case *player.Human:
			human = p
		case *player.Computer:
			computer = p
		}
	}

	color.Green("Score: %s %d - %s %d\n", human.Name(), human.Score(), computer.Name(), computer.Score())
	color.Green("Cards: %s %d - %s %d\n", human.Name(), len(human.WonCards()), computer.Name(), len(computer.WonCards()))
}

func (g *Game) ShowTable() {
	if top, ok := g.discardPile.TopCard(); ok {
		fmt.Printf("%d %s on the table, top is %s\n",
			len(g.discardPile.cards),
			pluralize("card", len(g.discardPile.cards)),
			top)
	} else {
		fmt.Println("No cards on the table.")
	}
}

func (g *Game) PlayTurn(p player.Player) bool {
	top, ok := g.discardPile.TopCard()
	curr := p.PlayCard(top)

	if !ok {
		g.discardPile.Add(curr)
		return false
	}

	if curr.Suit == top.Suit || curr.Rank == top.Rank {
		all := g.discardPile.TakeAll()
		all = append(all, curr)
		p.AddWonCards(all)
		p.AddPoints(all)
		g.discardPile.Clear()

		g.lastWinner = p
		return true
	} else {
		g.discardPile.Add(curr)
		return false
	}
}

func (g *Game) AllHandsEmpty() bool {
	for _, p := range g.players {
		if !p.IsHandEmpty() {
			return false
		}
	}
	return true
}

func pluralize(singular string, n int) string {
	if n == 1 {
		return singular
	}
	return singular + "s"
}
