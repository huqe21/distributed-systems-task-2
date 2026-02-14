package main

import "testing"

func TestNewDeck_Has52Cards(t *testing.T) {
	deck := NewDeck()
	if deck.Size() != 52 {
		t.Errorf("NewDeck() has %d cards, want 52", deck.Size())
	}
}

func TestNewDeck_AllUnique(t *testing.T) {
	deck := NewDeck()
	seen := make(map[string]bool)
	for _, c := range deck.Cards() {
		key := c.String()
		if seen[key] {
			t.Errorf("duplicate card found: %s", key)
		}
		seen[key] = true
	}
}

func TestDeck_Shuffle(t *testing.T) {
	deck1 := NewDeck()
	deck2 := NewDeck()
	deck2.Shuffle()

	// After shuffle, at least some cards should be in different positions
	different := 0
	cards1 := deck1.Cards()
	cards2 := deck2.Cards()
	for i := range cards1 {
		if !cards1[i].Equal(cards2[i]) {
			different++
		}
	}

	if different == 0 {
		t.Error("Shuffle() did not change any card positions")
	}
}

func TestDeck_Deal(t *testing.T) {
	deck := NewDeck()
	dealt, err := deck.Deal(5)
	if err != nil {
		t.Fatalf("Deal(5) unexpected error: %v", err)
	}
	if len(dealt) != 5 {
		t.Errorf("Deal(5) returned %d cards, want 5", len(dealt))
	}
	if deck.Size() != 47 {
		t.Errorf("after Deal(5), deck has %d cards, want 47", deck.Size())
	}
}

func TestDeck_Deal_TooMany(t *testing.T) {
	deck := NewDeck()
	_, err := deck.Deal(53)
	if err == nil {
		t.Error("Deal(53) expected error, got nil")
	}
}

func TestDeck_RemoveCards(t *testing.T) {
	deck := NewDeck()
	toRemove := []Card{
		{Hearts, Ace},
		{Spades, King},
	}

	newDeck := deck.RemoveCards(toRemove)
	if newDeck.Size() != 50 {
		t.Errorf("after removing 2 cards, deck has %d cards, want 50", newDeck.Size())
	}

	for _, c := range toRemove {
		if newDeck.Contains(c) {
			t.Errorf("removed card %s still in deck", c.String())
		}
	}
}

func TestDeck_Contains(t *testing.T) {
	deck := NewDeck()
	if !deck.Contains(Card{Hearts, Ace}) {
		t.Error("new deck should contain Heart Ace")
	}
}
