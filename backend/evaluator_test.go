package main

import (
	"sort"
	"strings"
	"testing"
)

// helper to parse space-separated card strings
func parseCardList(s string) []Card {
	s = strings.TrimSpace(s)
	if s == "" || s == "–" {
		return nil
	}
	parts := strings.Fields(s)
	cards, err := ParseCards(parts)
	if err != nil {
		panic("invalid test card: " + err.Error() + " in: " + s)
	}
	return cards
}

// helper to check that a hand result contains the expected best cards.
// Compares by rank only (order independent), since cards of the same rank
// but different suit are equivalent for hand evaluation purposes.
func cardsMatch(got, want []Card) bool {
	if len(got) != len(want) {
		return false
	}
	// Build sorted rank lists and compare
	gotRanks := make([]int, len(got))
	wantRanks := make([]int, len(want))
	for i := range got {
		gotRanks[i] = int(got[i].Rank)
		wantRanks[i] = int(want[i].Rank)
	}
	sort.Ints(gotRanks)
	sort.Ints(wantRanks)
	for i := range gotRanks {
		if gotRanks[i] != wantRanks[i] {
			return false
		}
	}
	return true
}

func TestEvaluateFive_RoyalFlush(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("HT HJ HQ HK HA")
	result := eval.EvaluateFive(cards)
	if result.Rank != RoyalFlush {
		t.Errorf("expected Royal Flush, got %s", result.RankName)
	}
}

func TestEvaluateFive_StraightFlush(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("H3 H4 H5 H6 H7")
	result := eval.EvaluateFive(cards)
	if result.Rank != StraightFlush {
		t.Errorf("expected Straight Flush, got %s", result.RankName)
	}
}

func TestEvaluateFive_FourOfAKind(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("HT ST CT DT HA")
	result := eval.EvaluateFive(cards)
	if result.Rank != FourOfAKind {
		t.Errorf("expected Four of a Kind, got %s", result.RankName)
	}
}

func TestEvaluateFive_FullHouse(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("HQ SQ DQ HT DT")
	result := eval.EvaluateFive(cards)
	if result.Rank != FullHouse {
		t.Errorf("expected Full House, got %s", result.RankName)
	}
}

func TestEvaluateFive_Flush(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("D3 D6 DT DK DA")
	result := eval.EvaluateFive(cards)
	if result.Rank != Flush {
		t.Errorf("expected Flush, got %s", result.RankName)
	}
}

func TestEvaluateFive_Straight(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("H3 S4 C5 S6 D7")
	result := eval.EvaluateFive(cards)
	if result.Rank != Straight {
		t.Errorf("expected Straight, got %s", result.RankName)
	}
}

func TestEvaluateFive_AceLowStraight(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("HA H2 S3 C4 D5")
	result := eval.EvaluateFive(cards)
	if result.Rank != Straight {
		t.Errorf("expected Straight, got %s", result.RankName)
	}
	// High card of ace-low straight is 5
	if len(result.TieBreakers) == 0 || result.TieBreakers[0] != Five {
		t.Errorf("ace-low straight tiebreaker should be 5, got %v", result.TieBreakers)
	}
}

func TestEvaluateFive_ThreeOfAKind(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("HJ SJ DJ SA C8")
	result := eval.EvaluateFive(cards)
	if result.Rank != ThreeOfAKind {
		t.Errorf("expected Three of a Kind, got %s", result.RankName)
	}
}

func TestEvaluateFive_TwoPair(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("HA SA D6 H6 CK")
	result := eval.EvaluateFive(cards)
	if result.Rank != TwoPair {
		t.Errorf("expected Two Pair, got %s", result.RankName)
	}
}

func TestEvaluateFive_OnePair(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("DK SK HT C8 C7")
	result := eval.EvaluateFive(cards)
	if result.Rank != OnePair {
		t.Errorf("expected One Pair, got %s", result.RankName)
	}
}

func TestEvaluateFive_HighCard(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("CA SK S9 D6 H4")
	result := eval.EvaluateFive(cards)
	if result.Rank != HighCard {
		t.Errorf("expected High Card, got %s", result.RankName)
	}
}

// ============================================================
// Excel Test Cases: Hand Comparison Tests
// Each test case from "Texas HoldEm Hand comparison test cases.xlsx"
// Tests both the original and permuted card orders
// ============================================================

type comparisonTest struct {
	name       string
	community  string
	p1Hand     string
	p1Best     string
	p2Hand     string
	p2Best     string
	wantResult int // 1 = p1 wins, 0 = tie, -1 = p2 wins
	wantRank   HandRank
}

var excelTests = []comparisonTest{
	// High Card
	{
		name: "HighCard_P1Wins_KickerK>Q",
		community: "D6 S9 H4 S3 C2", p1Hand: "SK CA", p1Best: "CA SK S9 D6 H4",
		p2Hand: "HA SQ", p2Best: "HA SQ S9 D6 H4", wantResult: 1, wantRank: HighCard,
	},
	{
		name: "HighCard_P1Wins_Permuted",
		community: "D6 S9 H4 S3 C2", p1Hand: "CA SK", p1Best: "D6 CA H4 SK S9",
		p2Hand: "SQ HA", p2Best: "HA D6 SQ H4 S9", wantResult: 1, wantRank: HighCard,
	},
	{
		name: "HighCard_Tie_BothAceKing",
		community: "D6 S9 H4 S3 C2", p1Hand: "SK CA", p1Best: "CA SK S9 D6 H4",
		p2Hand: "HA CK", p2Best: "HA SK S9 D6 H4", wantResult: 0, wantRank: HighCard,
	},
	{
		name: "HighCard_Tie_Permuted",
		community: "D6 S9 H4 S3 C2", p1Hand: "CA SK", p1Best: "S9 SK CA D6 H4",
		p2Hand: "CK HA", p2Best: "H4 HA S9 D6 SK", wantResult: 0, wantRank: HighCard,
	},
	{
		name: "HighCard_P1Wins_Q>J",
		community: "D6 S9 H4 H3 H2", p1Hand: "C7 DQ", p1Best: "DQ S9 C7 D6 H4",
		p2Hand: "C8 DJ", p2Best: "DJ S9 C8 D6 H4", wantResult: 1, wantRank: HighCard,
	},
	{
		name: "HighCard_P1Wins_Q>J_Permuted",
		community: "D6 S9 H4 H3 H2", p1Hand: "DQ C7", p1Best: "H4 S9 C7 D6 DQ",
		p2Hand: "DJ C8", p2Best: "C8 D6 DJ S9 H4", wantResult: 1, wantRank: HighCard,
	},

	// One Pair
	{
		name: "OnePair_P1Wins_KK>88",
		community: "SK HT C8 C7 D2", p1Hand: "DK C5", p1Best: "DK SK HT C8 C7",
		p2Hand: "H8 D5", p2Best: "H8 C8 SK HT C7", wantResult: 1, wantRank: OnePair,
	},
	{
		name: "OnePair_P1Wins_KK>88_Permuted",
		community: "SK HT C8 C7 D2", p1Hand: "C5 DK", p1Best: "DK HT C8 C7 SK",
		p2Hand: "D5 H8", p2Best: "HT H8 SK C7 C8", wantResult: 1, wantRank: OnePair,
	},
	{
		name: "OnePair_Tie_BothKK",
		community: "SK HT C8 C7 D2", p1Hand: "DK C4", p1Best: "DK SK HT C8 C7",
		p2Hand: "HK D5", p2Best: "HK SK HT C8 C7", wantResult: 0, wantRank: OnePair,
	},
	{
		name: "OnePair_Tie_BothKK_Permuted",
		community: "SK HT C8 C7 D2", p1Hand: "C4 DK", p1Best: "C8 DK SK HT C7",
		p2Hand: "D5 HK", p2Best: "HK C8 C7 SK HT", wantResult: 0, wantRank: OnePair,
	},
	{
		name: "OnePair_P2Wins_Kicker7>6",
		community: "HA DA ST C9 D4", p1Hand: "D5 C6", p1Best: "HA DA ST C9 C6",
		p2Hand: "H7 C2", p2Best: "HA DA ST C9 H7", wantResult: -1, wantRank: OnePair,
	},
	{
		name: "OnePair_P2Wins_Kicker7>6_Permuted",
		community: "HA DA ST C9 D4", p1Hand: "C6 D5", p1Best: "C6 C9 ST DA HA",
		p2Hand: "C2 H7", p2Best: "HA DA C9 ST H7", wantResult: -1, wantRank: OnePair,
	},

	// Two Pairs
	{
		name: "TwoPair_P1Wins_AA66>QQ66",
		community: "SA DQ CK D6 H6", p1Hand: "HA C3", p1Best: "HA SA D6 H6 CK",
		p2Hand: "CQ H4", p2Best: "CQ DQ D6 H6 SA", wantResult: 1, wantRank: TwoPair,
	},
	{
		name: "TwoPair_P1Wins_AA66>QQ66_Permuted",
		community: "SA DQ CK D6 H6", p1Hand: "C3 HA", p1Best: "CK D6 H6 HA SA",
		p2Hand: "H4 CQ", p2Best: "CQ DQ SA D6 H6", wantResult: 1, wantRank: TwoPair,
	},
	{
		name: "TwoPair_Tie_BothQQ66",
		community: "SA DQ CK D6 H6", p1Hand: "HQ C3", p1Best: "HQ DQ D6 H6 SA",
		p2Hand: "SQ H4", p2Best: "SQ DQ D6 H6 SA", wantResult: 0, wantRank: TwoPair,
	},
	{
		name: "TwoPair_Tie_BothQQ66_Permuted",
		community: "SA DQ CK D6 H6", p1Hand: "C3 HQ", p1Best: "SA HQ DQ D6 H6",
		p2Hand: "H4 SQ", p2Best: "SQ DQ SA D6 H6", wantResult: 0, wantRank: TwoPair,
	},
	{
		name: "TwoPair_P2Wins_AAKK>QQ66",
		community: "SA DQ CK D6 H5", p1Hand: "HQ C6", p1Best: "HQ DQ C6 D6 SA",
		p2Hand: "CA HK", p2Best: "CA SA HK CK DQ", wantResult: -1, wantRank: TwoPair,
	},
	{
		name: "TwoPair_P2Wins_AAKK>QQ66_Permuted",
		community: "SA DQ CK D6 H5", p1Hand: "C6 HQ", p1Best: "C6 D6 HQ DQ SA",
		p2Hand: "HK CA", p2Best: "DQ HK CK CA SA", wantResult: -1, wantRank: TwoPair,
	},

	// Three of a Kind
	{
		name: "ThreeOfAKind_P1Wins_JJJ>333",
		community: "SA D3 H2 C8 SJ", p1Hand: "HJ DJ", p1Best: "HJ SJ DJ SA C8",
		p2Hand: "C3 H3", p2Best: "D3 H3 C3 SA SJ", wantResult: 1, wantRank: ThreeOfAKind,
	},
	{
		name: "ThreeOfAKind_P1Wins_JJJ>333_Permuted",
		community: "SA D3 H2 C8 SJ", p1Hand: "DJ HJ", p1Best: "SA C8 HJ SJ DJ",
		p2Hand: "H3 C3", p2Best: "D3 SA SJ H3 C3", wantResult: 1, wantRank: ThreeOfAKind,
	},
	{
		name: "ThreeOfAKind_Tie_Both333",
		community: "SA D3 H3 C8 SJ", p1Hand: "C3 S2", p1Best: "D3 H3 C3 SA SJ",
		p2Hand: "S3 H2", p2Best: "D3 H3 S3 SA SJ", wantResult: 0, wantRank: ThreeOfAKind,
	},
	{
		name: "ThreeOfAKind_Tie_Both333_Permuted",
		community: "SA D3 H3 C8 SJ", p1Hand: "S2 C3", p1Best: "D3 SA H3 SJ C3",
		p2Hand: "H2 S3", p2Best: "SA D3 H3 S3 SJ", wantResult: 0, wantRank: ThreeOfAKind,
	},
	{
		name: "ThreeOfAKind_P2Wins_KickerK>T",
		community: "HA SA DA H3 HT", p1Hand: "S2 S5", p1Best: "HA SA DA HT S5",
		p2Hand: "H2 SK", p2Best: "HA SA DA SK HT", wantResult: -1, wantRank: ThreeOfAKind,
	},
	{
		name: "ThreeOfAKind_P2Wins_KickerK>T_Permuted",
		community: "HA SA DA H3 HT", p1Hand: "S5 S2", p1Best: "HA SA HT S5 DA",
		p2Hand: "SK H2", p2Best: "SK HA SA DA HT", wantResult: -1, wantRank: ThreeOfAKind,
	},

	// Straight
	{
		name: "Straight_P1Wins_7high>6high",
		community: "H3 S4 C5 S6 HT", p1Hand: "D7 HA", p1Best: "H3 S4 C5 S6 D7",
		p2Hand: "H2 SA", p2Best: "H2 H3 S4 C5 S6", wantResult: 1, wantRank: Straight,
	},
	{
		name: "Straight_P1Wins_7high>6high_Permuted",
		community: "H3 S4 C5 S6 HT", p1Hand: "HA D7", p1Best: "S6 D7 H3 S4 C5",
		p2Hand: "SA H2", p2Best: "H3 H2 C5 S4 S6", wantResult: 1, wantRank: Straight,
	},
	{
		name: "Straight_Tie_Both7high",
		community: "H3 S4 C5 S6 HT", p1Hand: "D7 HA", p1Best: "H3 S4 C5 S6 D7",
		p2Hand: "H7 SA", p2Best: "H3 S4 C5 S6 H7", wantResult: 0, wantRank: Straight,
	},
	{
		name: "Straight_Tie_Both7high_Permuted",
		community: "H3 S4 C5 S6 HT", p1Hand: "HA D7", p1Best: "C5 S6 D7 H3 S4",
		p2Hand: "SA H7", p2Best: "H3 S6 H7 S4 C5", wantResult: 0, wantRank: Straight,
	},
	{
		name: "Straight_P2Wins_6high>5high",
		community: "H2 H3 S4 C5 HT", p1Hand: "HA S3", p1Best: "HA H2 H3 S4 C5",
		p2Hand: "H6 SA", p2Best: "H2 H3 S4 C5 H6", wantResult: -1, wantRank: Straight,
	},
	{
		name: "Straight_P2Wins_6high>5high_Permuted",
		community: "H2 H3 S4 C5 HT", p1Hand: "S3 HA", p1Best: "H2 H3 S4 C5 HA",
		p2Hand: "SA H6", p2Best: "H3 S4 C5 H6 H2", wantResult: -1, wantRank: Straight,
	},

	// Flush
	{
		name: "Flush_P1Wins_A>Q",
		community: "D3 D6 DT C5 HQ", p1Hand: "DK DA", p1Best: "D3 D6 DT DK DA",
		p2Hand: "D2 DQ", p2Best: "D3 D6 DT D2 DQ", wantResult: 1, wantRank: Flush,
	},
	{
		name: "Flush_P1Wins_A>Q_Permuted",
		community: "D3 D6 DT C5 HQ", p1Hand: "DA DK", p1Best: "D3 D6 DA DT DK",
		p2Hand: "DQ D2", p2Best: "D3 DQ D6 DT D2", wantResult: 1, wantRank: Flush,
	},
	{
		name: "Flush_Tie_SameBoardFlush",
		community: "D3 D6 DT DJ DK", p1Hand: "C3 HA", p1Best: "D3 D6 DT DJ DK",
		p2Hand: "S9 HJ", p2Best: "D3 D6 DT DJ DK", wantResult: 0, wantRank: Flush,
	},
	{
		name: "Flush_Tie_SameBoardFlush_Permuted",
		community: "D3 D6 DT DJ DK", p1Hand: "HA C3", p1Best: "D6 DT DJ DK D3",
		p2Hand: "HJ S9", p2Best: "D3 DK D6 DT DJ", wantResult: 0, wantRank: Flush,
	},
	{
		name: "Flush_P2Wins_A>5",
		community: "D3 D6 DT C5 HQ", p1Hand: "D2 D5", p1Best: "D3 D6 DT D2 D5",
		p2Hand: "DJ DA", p2Best: "D3 D6 DT DJ DA", wantResult: -1, wantRank: Flush,
	},
	{
		name: "Flush_P2Wins_A>5_Permuted",
		community: "D3 D6 DT C5 HQ", p1Hand: "D5 D2", p1Best: "D2 D5 D3 D6 DT",
		p2Hand: "DA DJ", p2Best: "D3 DJ DA D6 DT", wantResult: -1, wantRank: Flush,
	},

	// Full House
	{
		name: "FullHouse_P1Wins_QQQ>TTT",
		community: "HQ SQ HT DT C3", p1Hand: "DQ C2", p1Best: "HQ SQ DQ HT DT",
		p2Hand: "CT C4", p2Best: "HQ SQ HT DT CT", wantResult: 1, wantRank: FullHouse,
	},
	{
		name: "FullHouse_P1Wins_QQQ>TTT_Permuted",
		community: "HQ SQ HT DT C3", p1Hand: "C2 DQ", p1Best: "HQ HT DT SQ DQ",
		p2Hand: "C4 CT", p2Best: "SQ HT HQ DT CT", wantResult: 1, wantRank: FullHouse,
	},
	{
		name: "FullHouse_Tie_BothQQQAA",
		community: "SA HQ SQ HT D8", p1Hand: "HA DQ", p1Best: "HA SA DQ HQ SQ",
		p2Hand: "DA CQ", p2Best: "DA SA CQ HQ SQ", wantResult: 0, wantRank: FullHouse,
	},
	{
		name: "FullHouse_Tie_BothQQQAA_Permuted",
		community: "SA HQ SQ HT D8", p1Hand: "DQ HA", p1Best: "DQ HQ SQ HA SA",
		p2Hand: "CQ DA", p2Best: "DA HQ SQ SA CQ", wantResult: 0, wantRank: FullHouse,
	},
	{
		name: "FullHouse_P2Wins_QQQ>TTT",
		community: "HQ SQ HT DT C3", p1Hand: "ST C2", p1Best: "HQ SQ HT DT ST",
		p2Hand: "CQ C4", p2Best: "HQ SQ CQ HT DT", wantResult: -1, wantRank: FullHouse,
	},
	{
		name: "FullHouse_P2Wins_QQQ>TTT_Permuted",
		community: "HQ SQ HT DT C3", p1Hand: "C2 ST", p1Best: "HT DT ST HQ SQ",
		p2Hand: "C4 CQ", p2Best: "HQ HT SQ DT CQ", wantResult: -1, wantRank: FullHouse,
	},

	// Four of a Kind
	{
		name: "FourOfAKind_P1Wins_KickerA>K",
		community: "HT ST CT DT HK", p1Hand: "HA S7", p1Best: "HT ST CT DT HA",
		p2Hand: "DJ C5", p2Best: "HT ST CT DT HK", wantResult: 1, wantRank: FourOfAKind,
	},
	{
		name: "FourOfAKind_P1Wins_KickerA>K_Permuted",
		community: "HT ST CT DT HK", p1Hand: "S7 HA", p1Best: "HT HA ST CT DT",
		p2Hand: "C5 DJ", p2Best: "ST CT DT HK HT", wantResult: 1, wantRank: FourOfAKind,
	},
	{
		name: "FourOfAKind_Tie_BothSameBoard",
		community: "S5 D5 C5 H5 HA", p1Hand: "CT HT", p1Best: "S5 D5 C5 H5 HA",
		p2Hand: "C4 SQ", p2Best: "S5 D5 C5 H5 HA", wantResult: 0, wantRank: FourOfAKind,
	},
	{
		name: "FourOfAKind_Tie_BothSameBoard_Permuted",
		community: "S5 D5 C5 H5 HA", p1Hand: "HT CT", p1Best: "HA S5 D5 C5 H5",
		p2Hand: "SQ C4", p2Best: "S5 D5 C5 H5 HA", wantResult: 0, wantRank: FourOfAKind,
	},
	{
		name: "FourOfAKind_P2Wins_KickerK>8",
		community: "HT ST CT DT S8", p1Hand: "C2 C3", p1Best: "HT ST CT DT S8",
		p2Hand: "C5 HK", p2Best: "HT ST CT DT HK", wantResult: -1, wantRank: FourOfAKind,
	},
	{
		name: "FourOfAKind_P2Wins_KickerK>8_Permuted",
		community: "HT ST CT DT S8", p1Hand: "C3 C2", p1Best: "CT DT S8 HT ST",
		p2Hand: "HK C5", p2Best: "CT DT HK HT ST", wantResult: -1, wantRank: FourOfAKind,
	},

	// Straight Flush
	{
		name: "StraightFlush_P1Wins_7high>6high",
		community: "H3 H4 H5 H6 HT", p1Hand: "H7 HA", p1Best: "H3 H4 H5 H6 H7",
		p2Hand: "H2 SA", p2Best: "H2 H3 H4 H5 H6", wantResult: 1, wantRank: StraightFlush,
	},
	{
		name: "StraightFlush_P1Wins_7high>6high_Permuted",
		community: "H3 H4 H5 H6 HT", p1Hand: "HA H7", p1Best: "H3 H4 H5 H7 H6",
		p2Hand: "SA H2", p2Best: "H4 H5 H2 H3 H6", wantResult: 1, wantRank: StraightFlush,
	},
	{
		name: "StraightFlush_Tie_BothSame",
		community: "H3 H4 H5 H6 H7", p1Hand: "HA ST", p1Best: "H3 H4 H5 H6 H7",
		p2Hand: "CQ D6", p2Best: "H3 H4 H5 H6 H7", wantResult: 0, wantRank: StraightFlush,
	},
	{
		name: "StraightFlush_Tie_BothSame_Permuted",
		community: "H3 H4 H5 H6 H7", p1Hand: "ST HA", p1Best: "H7 H6 H4 H3 H5",
		p2Hand: "D6 CQ", p2Best: "H3 H7 H4 H5 H6", wantResult: 0, wantRank: StraightFlush,
	},
	{
		name: "StraightFlush_P2Wins_Jhigh>Thigh",
		community: "S7 S8 S9 ST DK", p1Hand: "S6 C2", p1Best: "S6 S7 S8 S9 ST",
		p2Hand: "SJ D5", p2Best: "S7 S8 S9 ST SJ", wantResult: -1, wantRank: StraightFlush,
	},
	{
		name: "StraightFlush_P2Wins_Jhigh>Thigh_Permuted",
		community: "S7 S8 S9 ST DK", p1Hand: "C2 S6", p1Best: "S6 ST S7 S8 S9",
		p2Hand: "D5 SJ", p2Best: "S7 S8 SJ S9 ST", wantResult: -1, wantRank: StraightFlush,
	},

	// Royal Flush
	{
		name: "RoyalFlush_Tie_OnBoard",
		community: "DT DJ DQ DK DA", p1Hand: "", p1Best: "DT DJ DQ DK DA",
		p2Hand: "", p2Best: "DT DJ DQ DK DA", wantResult: 0, wantRank: RoyalFlush,
	},
}

func TestExcelComparisonTests(t *testing.T) {
	eval := NewEvaluator()

	for _, tc := range excelTests {
		t.Run(tc.name, func(t *testing.T) {
			community := parseCardList(tc.community)
			p1Hand := parseCardList(tc.p1Hand)
			p2Hand := parseCardList(tc.p2Hand)
			expectedP1Best := parseCardList(tc.p1Best)
			expectedP2Best := parseCardList(tc.p2Best)

			var result1, result2 HandResult

			if len(p1Hand) > 0 {
				result1 = eval.EvaluateSeven(p1Hand, community)
			} else {
				// Royal Flush on board - evaluate community only
				result1 = eval.EvaluateFive(community)
			}

			if len(p2Hand) > 0 {
				result2 = eval.EvaluateSeven(p2Hand, community)
			} else {
				result2 = eval.EvaluateFive(community)
			}

			// Check hand rank for both players
			if result1.Rank != tc.wantRank {
				t.Errorf("Player 1: expected %s, got %s", tc.wantRank.String(), result1.RankName)
			}
			if result2.Rank != tc.wantRank {
				t.Errorf("Player 2: expected %s, got %s", tc.wantRank.String(), result2.RankName)
			}

			// Check best cards (order independent)
			if !cardsMatch(result1.BestCards, expectedP1Best) {
				t.Errorf("Player 1 best cards: got %v, want %v",
					CardsToStrings(result1.BestCards), CardsToStrings(expectedP1Best))
			}
			if !cardsMatch(result2.BestCards, expectedP2Best) {
				t.Errorf("Player 2 best cards: got %v, want %v",
					CardsToStrings(result2.BestCards), CardsToStrings(expectedP2Best))
			}

			// Check comparison result
			cmp := eval.CompareHands(result1, result2)
			if cmp != tc.wantResult {
				t.Errorf("Comparison: got %d, want %d (p1: %s %v, p2: %s %v)",
					cmp, tc.wantResult,
					result1.RankName, result1.TieBreakers,
					result2.RankName, result2.TieBreakers)
			}
		})
	}
}

func TestCombinations_7Choose5(t *testing.T) {
	eval := NewEvaluator()
	cards := parseCardList("HA HK HQ HJ HT S2 D5")
	combos := eval.combinations(cards, 5)
	if len(combos) != 21 {
		t.Errorf("C(7,5) should be 21, got %d", len(combos))
	}
}
