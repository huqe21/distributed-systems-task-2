package main

import "sort"

// Evaluator evaluates poker hands and compares them
type Evaluator struct{}

// NewEvaluator creates a new Evaluator instance
func NewEvaluator() *Evaluator {
	return &Evaluator{}
}

// EvaluateSeven finds the best 5-card hand from 2 hole cards + 5 community cards.
// It checks all C(7,5) = 21 combinations and returns the best one.
func (e *Evaluator) EvaluateSeven(holeCards, communityCards []Card) HandResult {
	allCards := make([]Card, 0, len(holeCards)+len(communityCards))
	allCards = append(allCards, holeCards...)
	allCards = append(allCards, communityCards...)

	var bestResult HandResult
	first := true

	combinations := e.combinations(allCards, 5)
	for _, combo := range combinations {
		result := e.EvaluateFive(combo)
		if first || e.CompareHands(result, bestResult) > 0 {
			bestResult = result
			first = false
		}
	}

	return bestResult
}

// EvaluateFive evaluates exactly 5 cards and returns the hand result
func (e *Evaluator) EvaluateFive(cards []Card) HandResult {
	sorted := make([]Card, len(cards))
	copy(sorted, cards)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Rank > sorted[j].Rank
	})

	isFlush := e.isFlush(sorted)
	isStraight, straightHigh := e.isStraight(sorted)

	rankCounts := e.getRankCounts(sorted)

	if isFlush && isStraight && straightHigh == Ace {
		return HandResult{
			Rank:        RoyalFlush,
			RankName:    RoyalFlush.String(),
			BestCards:   sorted,
			TieBreakers: []Rank{},
		}
	}

	if isFlush && isStraight {
		cards := e.sortedStraightCards(sorted, straightHigh)
		return HandResult{
			Rank:        StraightFlush,
			RankName:    StraightFlush.String(),
			BestCards:   cards,
			TieBreakers: []Rank{straightHigh},
		}
	}

	if quads := e.findNOfAKind(rankCounts, 4); quads != 0 {
		kicker := e.findKickers(sorted, []Rank{quads}, 1)
		cards := e.orderCards(sorted, []Rank{quads}, kicker, 4)
		return HandResult{
			Rank:        FourOfAKind,
			RankName:    FourOfAKind.String(),
			BestCards:   cards,
			TieBreakers: append([]Rank{quads}, kicker...),
		}
	}

	trips := e.findNOfAKind(rankCounts, 3)
	pairs := e.findAllNOfAKind(rankCounts, 2)
	if trips != 0 && len(pairs) > 0 {
		pairRank := pairs[0] // highest pair
		cards := e.orderFullHouse(sorted, trips, pairRank)
		return HandResult{
			Rank:        FullHouse,
			RankName:    FullHouse.String(),
			BestCards:   cards,
			TieBreakers: []Rank{trips, pairRank},
		}
	}

	if isFlush {
		return HandResult{
			Rank:        Flush,
			RankName:    Flush.String(),
			BestCards:   sorted,
			TieBreakers: e.allRanks(sorted),
		}
	}

	if isStraight {
		cards := e.sortedStraightCards(sorted, straightHigh)
		return HandResult{
			Rank:        Straight,
			RankName:    Straight.String(),
			BestCards:   cards,
			TieBreakers: []Rank{straightHigh},
		}
	}

	if trips != 0 {
		kickers := e.findKickers(sorted, []Rank{trips}, 2)
		cards := e.orderCards(sorted, []Rank{trips}, kickers, 3)
		return HandResult{
			Rank:        ThreeOfAKind,
			RankName:    ThreeOfAKind.String(),
			BestCards:   cards,
			TieBreakers: append([]Rank{trips}, kickers...),
		}
	}

	if len(pairs) >= 2 {
		highPair := pairs[0]
		lowPair := pairs[1]
		kickers := e.findKickers(sorted, []Rank{highPair, lowPair}, 1)
		cards := e.orderTwoPair(sorted, highPair, lowPair, kickers)
		return HandResult{
			Rank:        TwoPair,
			RankName:    TwoPair.String(),
			BestCards:   cards,
			TieBreakers: append([]Rank{highPair, lowPair}, kickers...),
		}
	}

	if len(pairs) == 1 {
		pairRank := pairs[0]
		kickers := e.findKickers(sorted, []Rank{pairRank}, 3)
		cards := e.orderCards(sorted, []Rank{pairRank}, kickers, 2)
		return HandResult{
			Rank:        OnePair,
			RankName:    OnePair.String(),
			BestCards:   cards,
			TieBreakers: append([]Rank{pairRank}, kickers...),
		}
	}

	return HandResult{
		Rank:        HighCard,
		RankName:    HighCard.String(),
		BestCards:   sorted,
		TieBreakers: e.allRanks(sorted),
	}
}

// CompareHands compares two hand results. Returns:
//
//	1 if h1 is better (wins)
//	0 if equal (tie)
//
// -1 if h2 is better (wins)
func (e *Evaluator) CompareHands(h1, h2 HandResult) int {
	// Lower rank value = better hand
	if h1.Rank < h2.Rank {
		return 1
	}
	if h1.Rank > h2.Rank {
		return -1
	}

	// Same hand rank - compare tiebreakers
	for i := 0; i < len(h1.TieBreakers) && i < len(h2.TieBreakers); i++ {
		if h1.TieBreakers[i] > h2.TieBreakers[i] {
			return 1
		}
		if h1.TieBreakers[i] < h2.TieBreakers[i] {
			return -1
		}
	}

	return 0
}

// isFlush returns true if all 5 cards have the same suit
func (e *Evaluator) isFlush(cards []Card) bool {
	suit := cards[0].Suit
	for _, c := range cards[1:] {
		if c.Suit != suit {
			return false
		}
	}
	return true
}

// isStraight returns true if the 5 cards form a straight, and the high card rank.
// Handles the special case of A-2-3-4-5 (wheel/ace-low straight).
func (e *Evaluator) isStraight(cards []Card) (bool, Rank) {
	// Cards are sorted descending by rank
	// Check normal straight
	isNormal := true
	for i := 0; i < len(cards)-1; i++ {
		if cards[i].Rank-cards[i+1].Rank != 1 {
			isNormal = false
			break
		}
	}
	if isNormal {
		return true, cards[0].Rank
	}

	// Check ace-low straight: A-5-4-3-2
	if cards[0].Rank == Ace && cards[1].Rank == Five && cards[2].Rank == Four &&
		cards[3].Rank == Three && cards[4].Rank == Two {
		return true, Five // Ace-low straight, high card is 5
	}

	return false, 0
}

// getRankCounts returns a map of rank -> count
func (e *Evaluator) getRankCounts(cards []Card) map[Rank]int {
	counts := make(map[Rank]int)
	for _, c := range cards {
		counts[c.Rank]++
	}
	return counts
}

// findNOfAKind finds the highest rank that appears exactly n times
func (e *Evaluator) findNOfAKind(counts map[Rank]int, n int) Rank {
	var best Rank
	for rank, count := range counts {
		if count == n && rank > best {
			best = rank
		}
	}
	return best
}

// findAllNOfAKind finds all ranks that appear exactly n times, sorted descending
func (e *Evaluator) findAllNOfAKind(counts map[Rank]int, n int) []Rank {
	var result []Rank
	for rank, count := range counts {
		if count == n {
			result = append(result, rank)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i] > result[j]
	})
	return result
}

// findKickers finds the top n kicker ranks, excluding the specified ranks
func (e *Evaluator) findKickers(cards []Card, excludeRanks []Rank, n int) []Rank {
	exclude := make(map[Rank]bool)
	for _, r := range excludeRanks {
		exclude[r] = true
	}

	var kickers []Rank
	for _, c := range cards {
		if !exclude[c.Rank] {
			kickers = append(kickers, c.Rank)
			if len(kickers) == n {
				break
			}
		}
	}
	return kickers
}

// allRanks returns all ranks from the sorted cards
func (e *Evaluator) allRanks(cards []Card) []Rank {
	ranks := make([]Rank, len(cards))
	for i, c := range cards {
		ranks[i] = c.Rank
	}
	return ranks
}

// orderCards orders cards with the matched ranks first, then kickers
func (e *Evaluator) orderCards(cards []Card, matchedRanks []Rank, kickers []Rank, matchCount int) []Card {
	matched := make(map[Rank]bool)
	for _, r := range matchedRanks {
		matched[r] = true
	}

	result := make([]Card, 0, 5)

	// Add matched cards first
	for _, r := range matchedRanks {
		for _, c := range cards {
			if c.Rank == r {
				result = append(result, c)
			}
		}
	}

	// Add kicker cards
	for _, r := range kickers {
		for _, c := range cards {
			if c.Rank == r && !matched[c.Rank] {
				result = append(result, c)
				break
			}
		}
	}

	return result
}

// orderFullHouse orders: 3 of trips first, then 2 of pair
func (e *Evaluator) orderFullHouse(cards []Card, tripsRank, pairRank Rank) []Card {
	result := make([]Card, 0, 5)
	for _, c := range cards {
		if c.Rank == tripsRank {
			result = append(result, c)
		}
	}
	for _, c := range cards {
		if c.Rank == pairRank {
			result = append(result, c)
		}
	}
	return result
}

// orderTwoPair orders: high pair, low pair, kicker
func (e *Evaluator) orderTwoPair(cards []Card, highPair, lowPair Rank, kickers []Rank) []Card {
	result := make([]Card, 0, 5)
	for _, c := range cards {
		if c.Rank == highPair {
			result = append(result, c)
		}
	}
	for _, c := range cards {
		if c.Rank == lowPair {
			result = append(result, c)
		}
	}
	for _, r := range kickers {
		for _, c := range cards {
			if c.Rank == r && c.Rank != highPair && c.Rank != lowPair {
				result = append(result, c)
				break
			}
		}
	}
	return result
}

// sortedStraightCards returns cards in straight order (high to low).
// For ace-low straight, the ace is placed at the end.
func (e *Evaluator) sortedStraightCards(cards []Card, highRank Rank) []Card {
	if highRank == Five {
		// Ace-low straight: order is 5, 4, 3, 2, A
		result := make([]Card, 0, 5)
		rankOrder := []Rank{Five, Four, Three, Two, Ace}
		for _, r := range rankOrder {
			for _, c := range cards {
				if c.Rank == r {
					result = append(result, c)
					break
				}
			}
		}
		return result
	}
	return cards
}

// combinations generates all combinations of n elements from the input slice
func (e *Evaluator) combinations(cards []Card, n int) [][]Card {
	var result [][]Card
	combo := make([]Card, n)
	e.combinationsHelper(cards, combo, 0, 0, n, &result)
	return result
}

func (e *Evaluator) combinationsHelper(cards, combo []Card, start, index, n int, result *[][]Card) {
	if index == n {
		c := make([]Card, n)
		copy(c, combo)
		*result = append(*result, c)
		return
	}

	for i := start; i <= len(cards)-(n-index); i++ {
		combo[index] = cards[i]
		e.combinationsHelper(cards, combo, i+1, index+1, n, result)
	}
}
