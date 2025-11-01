package strategy

import (
	"IndigoCardGame/internal/card"
	"math/rand/v2"
	"slices"
)

type OpenTable struct{}

func (s OpenTable) IsApplicable(hand []card.Card, top *card.Card) bool {
	if top == nil {
		return true
	}
	return !slices.ContainsFunc(hand, func(c card.Card) bool { return c.IsCandidate(top) })
}

func (s OpenTable) ChooseCard(hand []card.Card, _ *card.Card) card.Card {
	idx := rand.IntN(len(hand))
	return hand[idx]
}
