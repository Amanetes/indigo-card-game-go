package player

import (
	"IndigoCardGame/internal/card"
	"IndigoCardGame/internal/strategy"

	"github.com/fatih/color"
)

type Computer struct {
	name       string
	hand       *Hand
	wonCards   []card.Card
	score      int
	strategies []strategy.Strategy
}

func (comp *Computer) WonCards() []card.Card {
	return comp.wonCards
}

func (comp *Computer) Score() int {
	return comp.score
}

func (comp *Computer) AddWonCards(cards []card.Card) {
	comp.wonCards = append(comp.wonCards, cards...)
}

func (comp *Computer) Name() string {
	return comp.name
}

func (comp *Computer) AddPoints(cards []card.Card) {
	var pts int

	for _, c := range cards {
		if c.IsValuable() {
			pts++
		}
	}

	comp.score += pts
}

func NewComputer(name string) *Computer {
	return &Computer{
		name: name,
		hand: NewHand(),
		strategies: []strategy.Strategy{
			strategy.SingleCard{},
			strategy.SingleCandidate{},
			strategy.OpenTable{},
			strategy.MultiCandidate{},
		},
	}
}

func (comp *Computer) PlayCard(top *card.Card) card.Card {
	strat := comp.pickStrategy(comp.hand.cards, top)
	chosenCard := strat.ChooseCard(comp.hand.cards, top)

	for i, c := range comp.hand.cards {
		if c == chosenCard {
			comp.RemoveCardAt(i)
			break
		}
	}

	color.Magenta("Computer plays %s\n", chosenCard)
	return chosenCard
}

func (comp *Computer) TakeCard(c card.Card) {
	comp.hand.Add(c)
}

func (comp *Computer) RemoveCardAt(i int) (card.Card, bool) {
	return comp.hand.RemoveAt(i)
}

func (comp *Computer) IsHandEmpty() bool {
	return comp.hand.IsEmpty()
}

func (comp *Computer) pickStrategy(hand []card.Card, top *card.Card) strategy.Strategy {
	for _, s := range comp.strategies {
		if s.IsApplicable(hand, top) {
			return s
		}
	}
	// Если не удалось выбрать стратегию - это баг, поэтому паника
	panic("no applicable strategy for computer player")
}

func (comp *Computer) AddBonus(pts int) {
	comp.score += pts
}
