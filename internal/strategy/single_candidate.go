package strategy

import (
	"IndigoCardGame/internal/card"
	"slices"
)

type SingleCandidate struct{}

func (s SingleCandidate) IsApplicable(hand []card.Card, top *card.Card) bool {
	return slices.ContainsFunc(hand, func(c card.Card) bool { return c.IsCandidate(top) })
}

func (s SingleCandidate) ChooseCard(hand []card.Card, top *card.Card) card.Card {
	for _, c := range hand {
		if c.IsCandidate(top) {
			return c
		}
	}

	panic("Broken strategy!")
}
