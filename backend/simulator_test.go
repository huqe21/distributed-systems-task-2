package main

import (
	"testing"
)

func TestSimulator_RoyalFlushOnBoard(t *testing.T) {
	sim := NewSimulator()
	holeCards := parseCardList("S2 S3")
	community := parseCardList("HT HJ HQ HK HA")

	result := sim.Simulate(holeCards, community, 4, 1000)

	// With Royal Flush on board, everyone ties
	if result.TieProbability < 0.9 {
		t.Errorf("Royal Flush on board should result in mostly ties, got win=%.2f tie=%.2f",
			result.WinProbability, result.TieProbability)
	}
}

func TestSimulator_PocketAces(t *testing.T) {
	sim := NewSimulator()
	holeCards := parseCardList("HA SA")

	result := sim.Simulate(holeCards, nil, 2, 5000)

	// Pocket aces heads-up should win roughly 80-85% of the time
	if result.WinProbability < 0.70 || result.WinProbability > 0.95 {
		t.Errorf("Pocket aces heads-up win probability %.2f is outside expected range [0.70, 0.95]",
			result.WinProbability)
	}
}

func TestSimulator_StrongFlushDraw(t *testing.T) {
	sim := NewSimulator()
	holeCards := parseCardList("HA HK")
	community := parseCardList("HQ HJ HT")

	// Royal flush already made - should win almost always
	result := sim.Simulate(holeCards, community, 4, 1000)

	if result.WinProbability < 0.90 {
		t.Errorf("Royal flush made should win >90%%, got %.2f", result.WinProbability)
	}
}

func TestSimulator_SimulationCount(t *testing.T) {
	sim := NewSimulator()
	holeCards := parseCardList("HA SA")

	result := sim.Simulate(holeCards, nil, 2, 100)

	if result.SimulationsRun != 100 {
		t.Errorf("expected 100 simulations, got %d", result.SimulationsRun)
	}
}

func TestSimulator_NoCommunityCards(t *testing.T) {
	sim := NewSimulator()
	holeCards := parseCardList("H2 S7")

	// Should not panic with no community cards
	result := sim.Simulate(holeCards, nil, 2, 100)

	if result.SimulationsRun != 100 {
		t.Errorf("expected 100 simulations, got %d", result.SimulationsRun)
	}
	if result.WinProbability < 0 || result.WinProbability > 1 {
		t.Errorf("win probability %.2f out of range [0, 1]", result.WinProbability)
	}
}
