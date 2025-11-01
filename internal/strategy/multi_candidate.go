package strategy

import (
	"IndigoCardGame/internal/card"
	"math/rand/v2"
)

type MultiCandidate struct{}

func (s MultiCandidate) IsApplicable(hand []card.Card, top *card.Card) bool {
	if top == nil {
		return false
	}
	n := 0
	for _, c := range hand {
		if c.IsCandidate(top) {
			n++
			if n > 1 {
				return true
			}
		}
	}
	return false
}

func (s MultiCandidate) ChooseCard(hand []card.Card, top *card.Card) card.Card {
	var candidates []card.Card
	var sameSuits []card.Card
	var sameRanks []card.Card

	for _, c := range hand {
		if !c.IsCandidate(top) {
			continue
		}
		candidates = append(candidates, c)
		if c.Suit == top.Suit {
			sameSuits = append(sameSuits, c)
		}
		if c.Rank == top.Rank {
			sameRanks = append(sameRanks, c)
		}
	}

	switch {
	case len(sameSuits) >= 2:
		return sameSuits[rand.IntN(len(sameSuits))]
	case len(sameRanks) >= 2:
		return sameRanks[rand.IntN(len(sameRanks))]
	default:
		return candidates[rand.IntN(len(candidates))]
	}
}
