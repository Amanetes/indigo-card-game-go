package game

import (
	"IndigoCardGame/internal/card"
	"strings"
)

type DiscardPile struct {
	cards []card.Card
}

func NewDiscardPile() *DiscardPile {
	return &DiscardPile{cards: make([]card.Card, 0)}
}

func (d *DiscardPile) Add(card card.Card) {
	d.cards = append(d.cards, card)
}

func (d *DiscardPile) IsEmpty() bool {
	return len(d.cards) == 0
}

func (d *DiscardPile) String() string {
	parts := make([]string, len(d.cards))
	for i, c := range d.cards {
		parts[i] = c.String()
	}
	return strings.Join(parts, " ")
}

func (d *DiscardPile) TopCard() (*card.Card, bool) {
	if len(d.cards) == 0 {
		return nil, false
	}
	return &d.cards[len(d.cards)-1], true
}

func (d *DiscardPile) Clear() {
	d.cards = d.cards[:0]
}

func (d *DiscardPile) TakeAll() []card.Card {
	return append([]card.Card(nil), d.cards...)
}
