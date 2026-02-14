package main

import "fmt"

// Suit represents a card suit
type Suit int

const (
	Hearts   Suit = iota // H
	Diamonds             // D
	Clubs                // C
	Spades               // S
)

// SuitNames maps Suit to its display name
var SuitNames = map[Suit]string{
	Hearts:   "Hearts",
	Diamonds: "Diamonds",
	Clubs:    "Clubs",
	Spades:   "Spades",
}

// suitFromChar converts a character to a Suit
func suitFromChar(c byte) (Suit, error) {
	switch c {
	case 'H':
		return Hearts, nil
	case 'D':
		return Diamonds, nil
	case 'C':
		return Clubs, nil
	case 'S':
		return Spades, nil
	default:
		return 0, fmt.Errorf("invalid suit character: %c", c)
	}
}

// Char returns the single-character representation of the suit
func (s Suit) Char() byte {
	switch s {
	case Hearts:
		return 'H'
	case Diamonds:
		return 'D'
	case Clubs:
		return 'C'
	case Spades:
		return 'S'
	default:
		return '?'
	}
}

// Rank represents a card rank (2-14, where 14 = Ace)
type Rank int

const (
	Two   Rank = 2
	Three Rank = 3
	Four  Rank = 4
	Five  Rank = 5
	Six   Rank = 6
	Seven Rank = 7
	Eight Rank = 8
	Nine  Rank = 9
	Ten   Rank = 10
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
	Ace   Rank = 14
)

// rankFromChar converts a character to a Rank
func rankFromChar(c byte) (Rank, error) {
	switch c {
	case '2':
		return Two, nil
	case '3':
		return Three, nil
	case '4':
		return Four, nil
	case '5':
		return Five, nil
	case '6':
		return Six, nil
	case '7':
		return Seven, nil
	case '8':
		return Eight, nil
	case '9':
		return Nine, nil
	case 'T':
		return Ten, nil
	case 'J':
		return Jack, nil
	case 'Q':
		return Queen, nil
	case 'K':
		return King, nil
	case 'A':
		return Ace, nil
	default:
		return 0, fmt.Errorf("invalid rank character: %c", c)
	}
}

// Char returns the single-character representation of the rank
func (r Rank) Char() byte {
	switch r {
	case Two:
		return '2'
	case Three:
		return '3'
	case Four:
		return '4'
	case Five:
		return '5'
	case Six:
		return '6'
	case Seven:
		return '7'
	case Eight:
		return '8'
	case Nine:
		return '9'
	case Ten:
		return 'T'
	case Jack:
		return 'J'
	case Queen:
		return 'Q'
	case King:
		return 'K'
	case Ace:
		return 'A'
	default:
		return '?'
	}
}

// Card represents a playing card with a Suit and Rank
type Card struct {
	Suit Suit
	Rank Rank
}

// ParseCard parses a 2-character string into a Card.
// Format: first char = suit (H/D/C/S), second char = rank (2-9/T/J/Q/K/A)
// Example: "HA" → Card{Hearts, Ace}, "CT" → Card{Clubs, Ten}
func ParseCard(s string) (Card, error) {
	if len(s) != 2 {
		return Card{}, fmt.Errorf("card string must be exactly 2 characters, got %q", s)
	}

	suit, err := suitFromChar(s[0])
	if err != nil {
		return Card{}, err
	}

	rank, err := rankFromChar(s[1])
	if err != nil {
		return Card{}, err
	}

	return Card{Suit: suit, Rank: rank}, nil
}

// String returns the 2-character string representation of the card
func (c Card) String() string {
	return string([]byte{c.Suit.Char(), c.Rank.Char()})
}

// Equal returns true if two cards have the same suit and rank
func (c Card) Equal(other Card) bool {
	return c.Suit == other.Suit && c.Rank == other.Rank
}

// ParseCards parses a slice of card strings into a slice of Cards
func ParseCards(strings []string) ([]Card, error) {
	cards := make([]Card, len(strings))
	for i, s := range strings {
		card, err := ParseCard(s)
		if err != nil {
			return nil, fmt.Errorf("invalid card at position %d: %w", i, err)
		}
		cards[i] = card
	}
	return cards, nil
}

// CardsToStrings converts a slice of Cards to their string representations
func CardsToStrings(cards []Card) []string {
	result := make([]string, len(cards))
	for i, c := range cards {
		result[i] = c.String()
	}
	return result
}
