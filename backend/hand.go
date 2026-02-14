package main

// HandRank represents the ranking of a poker hand (1 = best, 10 = worst)
type HandRank int

const (
	RoyalFlush    HandRank = 1
	StraightFlush HandRank = 2
	FourOfAKind   HandRank = 3
	FullHouse     HandRank = 4
	Flush         HandRank = 5
	Straight      HandRank = 6
	ThreeOfAKind  HandRank = 7
	TwoPair       HandRank = 8
	OnePair       HandRank = 9
	HighCard      HandRank = 10
)

// HandRankNames maps HandRank to display name
var HandRankNames = map[HandRank]string{
	RoyalFlush:    "Royal Flush",
	StraightFlush: "Straight Flush",
	FourOfAKind:   "Four of a Kind",
	FullHouse:     "Full House",
	Flush:         "Flush",
	Straight:      "Straight",
	ThreeOfAKind:  "Three of a Kind",
	TwoPair:       "Two Pair",
	OnePair:       "One Pair",
	HighCard:      "High Card",
}

// String returns the display name of the hand rank
func (hr HandRank) String() string {
	if name, ok := HandRankNames[hr]; ok {
		return name
	}
	return "Unknown"
}

// HandResult represents the result of evaluating a poker hand
type HandResult struct {
	Rank      HandRank // The hand ranking (1-10)
	RankName  string   // Display name of the hand
	BestCards []Card   // The best 5 cards making up this hand
	// TieBreakers are the rank values used for comparing hands of the same type.
	// The order depends on the hand type:
	// - High Card: [highest, ..., lowest]
	// - One Pair: [pair rank, kicker1, kicker2, kicker3]
	// - Two Pair: [high pair rank, low pair rank, kicker]
	// - Three of a Kind: [trips rank, kicker1, kicker2]
	// - Straight: [high card rank] (Ace-low straight uses 5)
	// - Flush: [highest, ..., lowest]
	// - Full House: [trips rank, pair rank]
	// - Four of a Kind: [quads rank, kicker]
	// - Straight Flush: [high card rank]
	// - Royal Flush: [] (no tiebreaker needed)
	TieBreakers []Rank
}
