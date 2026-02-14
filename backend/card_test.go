package main

import "testing"

func TestParseCard_Valid(t *testing.T) {
	tests := []struct {
		input    string
		wantSuit Suit
		wantRank Rank
	}{
		{"HA", Hearts, Ace},
		{"S7", Spades, Seven},
		{"CT", Clubs, Ten},
		{"DK", Diamonds, King},
		{"HQ", Hearts, Queen},
		{"SJ", Spades, Jack},
		{"C2", Clubs, Two},
		{"D9", Diamonds, Nine},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			card, err := ParseCard(tt.input)
			if err != nil {
				t.Fatalf("ParseCard(%q) unexpected error: %v", tt.input, err)
			}
			if card.Suit != tt.wantSuit {
				t.Errorf("ParseCard(%q).Suit = %v, want %v", tt.input, card.Suit, tt.wantSuit)
			}
			if card.Rank != tt.wantRank {
				t.Errorf("ParseCard(%q).Rank = %v, want %v", tt.input, card.Rank, tt.wantRank)
			}
		})
	}
}

func TestParseCard_Invalid(t *testing.T) {
	tests := []string{
		"",    // too short
		"H",   // too short
		"HAA", // too long
		"X5",  // invalid suit
		"H1",  // invalid rank
		"ZZ",  // both invalid
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			_, err := ParseCard(input)
			if err == nil {
				t.Errorf("ParseCard(%q) expected error, got nil", input)
			}
		})
	}
}

func TestCard_String(t *testing.T) {
	tests := []struct {
		card Card
		want string
	}{
		{Card{Hearts, Ace}, "HA"},
		{Card{Spades, Seven}, "S7"},
		{Card{Clubs, Ten}, "CT"},
		{Card{Diamonds, King}, "DK"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := tt.card.String()
			if got != tt.want {
				t.Errorf("Card.String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseCard_RoundTrip(t *testing.T) {
	inputs := []string{"HA", "S7", "CT", "DK", "HQ", "SJ", "C2", "D9", "HT", "S3"}
	for _, input := range inputs {
		card, err := ParseCard(input)
		if err != nil {
			t.Fatalf("ParseCard(%q) unexpected error: %v", input, err)
		}
		got := card.String()
		if got != input {
			t.Errorf("Round-trip failed: ParseCard(%q).String() = %q", input, got)
		}
	}
}

func TestCard_Equal(t *testing.T) {
	c1 := Card{Hearts, Ace}
	c2 := Card{Hearts, Ace}
	c3 := Card{Spades, Ace}

	if !c1.Equal(c2) {
		t.Error("identical cards should be equal")
	}
	if c1.Equal(c3) {
		t.Error("different suited cards should not be equal")
	}
}

func TestParseCards(t *testing.T) {
	cards, err := ParseCards([]string{"HA", "SK", "CT"})
	if err != nil {
		t.Fatalf("ParseCards unexpected error: %v", err)
	}
	if len(cards) != 3 {
		t.Fatalf("expected 3 cards, got %d", len(cards))
	}
	if cards[0].String() != "HA" || cards[1].String() != "SK" || cards[2].String() != "CT" {
		t.Error("parsed cards don't match expected values")
	}
}

func TestParseCards_Invalid(t *testing.T) {
	_, err := ParseCards([]string{"HA", "XX", "CT"})
	if err == nil {
		t.Error("expected error for invalid card, got nil")
	}
}
