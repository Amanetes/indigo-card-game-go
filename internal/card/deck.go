package card

import "math/rand/v2"

type Deck struct {
	cards []Card
}

func NewDeck() *Deck {
	maxCards := len(AllRanks) * len(AllSuits)
	cards := make([]Card, 0, maxCards)

	for _, s := range AllSuits {
		for _, r := range AllRanks {
			cards = append(cards, Card{Suit: s, Rank: r})
		}
	}
	return &Deck{cards: cards}
}

func (d *Deck) Shuffle() {
	cards := d.cards
	rand.Shuffle(len(cards), func(i, j int) {
		cards[i], cards[j] = cards[j], cards[i]
	})
}

// Draw Вытянуть карту из конца колоды, чтобы не сдвигать слайс
func (d *Deck) Draw() (Card, bool) {
	if len(d.cards) == 0 {
		return Card{}, false
	}

	last := len(d.cards) - 1
	c := d.cards[last]
	d.cards = d.cards[:last]
	return c, true
}

func (d *Deck) IsEmpty() bool {
	return len(d.cards) == 0
}
