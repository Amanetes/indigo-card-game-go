package strategy

import "IndigoCardGame/internal/card"

type SingleCard struct{}

func (s SingleCard) ChooseCard(hand []card.Card, _ *card.Card) card.Card {
	return hand[0]
}

func (s SingleCard) IsApplicable(hand []card.Card, _ *card.Card) bool {
	return len(hand) == 1
}
