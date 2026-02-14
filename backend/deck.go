package main

import (
	"fmt"
	"math/rand"
)

// Deck represents a collection of playing cards
type Deck struct {
	cards []Card
}

// NewDeck creates a standard 52-card deck
func NewDeck() *Deck {
	cards := make([]Card, 0, 52)
	suits := []Suit{Hearts, Diamonds, Clubs, Spades}
	ranks := []Rank{Two, Three, Four, Five, Six, Seven, Eight, Nine, Ten, Jack, Queen, King, Ace}

	for _, suit := range suits {
		for _, rank := range ranks {
			cards = append(cards, Card{Suit: suit, Rank: rank})
		}
	}

	return &Deck{cards: cards}
}

// Size returns the number of cards remaining in the deck
func (d *Deck) Size() int {
	return len(d.cards)
}

// Cards returns a copy of the cards in the deck
func (d *Deck) Cards() []Card {
	result := make([]Card, len(d.cards))
	copy(result, d.cards)
	return result
}

// Shuffle randomizes the order of cards using Fisher-Yates algorithm
func (d *Deck) Shuffle() {
	for i := len(d.cards) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		d.cards[i], d.cards[j] = d.cards[j], d.cards[i]
	}
}

// Deal removes and returns n cards from the top of the deck
func (d *Deck) Deal(n int) ([]Card, error) {
	if n > len(d.cards) {
		return nil, fmt.Errorf("cannot deal %d cards from deck with %d cards", n, len(d.cards))
	}
	if n < 0 {
		return nil, fmt.Errorf("cannot deal negative number of cards")
	}

	dealt := make([]Card, n)
	copy(dealt, d.cards[:n])
	d.cards = d.cards[n:]
	return dealt, nil
}

// RemoveCards creates a new Deck with the specified cards removed
func (d *Deck) RemoveCards(toRemove []Card) *Deck {
	removeSet := make(map[string]bool)
	for _, c := range toRemove {
		removeSet[c.String()] = true
	}

	remaining := make([]Card, 0, len(d.cards)-len(toRemove))
	for _, c := range d.cards {
		if !removeSet[c.String()] {
			remaining = append(remaining, c)
		}
	}

	return &Deck{cards: remaining}
}

// Contains returns true if the deck contains the specified card
func (d *Deck) Contains(card Card) bool {
	for _, c := range d.cards {
		if c.Equal(card) {
			return true
		}
	}
	return false
}
