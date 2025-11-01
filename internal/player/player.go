package player

import (
	"IndigoCardGame/internal/card"
)

type Player interface {
	TakeCard(c card.Card)
	IsHandEmpty() bool
	PlayCard(top *card.Card) card.Card
	AddPoints(cards []card.Card)
	AddWonCards(cards []card.Card)
	Score() int
	WonCards() []card.Card
	Name() string
	RemoveCardAt(i int) (card.Card, bool)
	AddBonus(pts int)
}
