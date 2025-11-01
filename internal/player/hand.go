package player

import (
	"IndigoCardGame/internal/card"
	"fmt"
	"slices"
	"strings"
)

type Hand struct {
	cards []card.Card
}

func NewHand() *Hand {
	return &Hand{}
}

func (h *Hand) IsEmpty() bool {
	return len(h.cards) == 0
}

func (h *Hand) Add(card card.Card) {
	h.cards = append(h.cards, card)
}

func (h *Hand) RemoveAt(i int) (card.Card, bool) {
	if i < 0 || i >= len(h.cards) {
		return card.Card{}, false
	}

	c := h.cards[i]
	h.cards = slices.Delete(h.cards, i, i+1)
	return c, true
}

func (h *Hand) Show() string {
	parts := make([]string, len(h.cards))
	for i, c := range h.cards {
		parts[i] = fmt.Sprintf("%d)%s", i+1, c.String())
	}

	return strings.Join(parts, " ")
}

func (h *Hand) Size() int { return len(h.cards) }
