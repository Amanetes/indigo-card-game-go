package strategy

import "IndigoCardGame/internal/card"

type Strategy interface {
	ChooseCard(hand []card.Card, top *card.Card) card.Card
	IsApplicable(hand []card.Card, top *card.Card) bool
}
