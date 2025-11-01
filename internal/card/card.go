package card

import (
	"fmt"

	"github.com/fatih/color"
)

const (
	Clubs    Suit = "Clubs"
	Diamonds Suit = "Diamonds"
	Hearts   Suit = "Hearts"
	Spades   Suit = "Spades"
)

const (
	ClubsSymbol    = "♣"
	DiamondsSymbol = "♦"
	HeartsSymbol   = "♥"
	SpadesSymbol   = "♠"
)

const (
	Two   Rank = "2"
	Three Rank = "3"
	Four  Rank = "4"
	Five  Rank = "5"
	Six   Rank = "6"
	Seven Rank = "7"
	Eight Rank = "8"
	Nine  Rank = "9"
	Ten   Rank = "10"
	Jack  Rank = "J"
	Queen Rank = "Q"
	King  Rank = "K"
	Ace   Rank = "A"
)

type Suit string
type Rank string

type Card struct {
	Rank Rank
	Suit Suit
}

func (s Suit) Symbol() string {
	switch s {
	case Clubs:
		return ClubsSymbol
	case Diamonds:
		return DiamondsSymbol
	case Hearts:
		return HeartsSymbol
	case Spades:
		return SpadesSymbol
	default:
		return "?"
	}
}

func (c Card) String() string {
	suitSymbol := c.Suit.Symbol()

	switch c.Suit {
	case Hearts, Diamonds:
		suitSymbol = color.RedString(suitSymbol)
	case Clubs, Spades:
		suitSymbol = color.BlackString(suitSymbol)
	}
	return fmt.Sprintf("%s%s", c.Rank, suitSymbol)
}

var AllRanks = []Rank{
	Two, Three, Four, Five, Six, Seven,
	Eight, Nine, Ten, Jack, Queen, King, Ace,
}

var AllSuits = []Suit{
	Clubs, Diamonds, Hearts, Spades,
}

var ValuableCards = map[Rank]struct{}{
	"10": {},
	"J":  {},
	"Q":  {},
	"K":  {},
	"A":  {},
}

func (c Card) IsValuable() bool {
	_, ok := ValuableCards[c.Rank]
	return ok
}

func (c Card) IsCandidate(top *Card) bool {
	return top != nil && (c.Rank == top.Rank || c.Suit == top.Suit)
}
