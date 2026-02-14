package main

// SimulationResult holds the result of a Monte Carlo simulation
type SimulationResult struct {
	WinProbability  float64 `json:"win_probability"`
	TieProbability  float64 `json:"tie_probability"`
	SimulationsRun  int     `json:"simulations_run"`
}

// Simulator performs Monte Carlo simulations for poker win probability
type Simulator struct {
	evaluator *Evaluator
}

// NewSimulator creates a new Simulator instance
func NewSimulator() *Simulator {
	return &Simulator{
		evaluator: NewEvaluator(),
	}
}

// Simulate estimates the win probability for the given hole cards using Monte Carlo simulation.
// Parameters:
//   - holeCards: the player's 2 hole cards
//   - communityCards: 0-5 known community cards
//   - numPlayers: total number of players (including the player)
//   - numSimulations: number of Monte Carlo iterations
func (s *Simulator) Simulate(holeCards, communityCards []Card, numPlayers, numSimulations int) SimulationResult {
	wins := 0
	ties := 0

	// Build a deck without the known cards
	knownCards := make([]Card, 0, len(holeCards)+len(communityCards))
	knownCards = append(knownCards, holeCards...)
	knownCards = append(knownCards, communityCards...)

	remainingCommunity := 5 - len(communityCards)
	opponents := numPlayers - 1

	for i := 0; i < numSimulations; i++ {
		// Create a fresh deck without known cards and shuffle
		deck := NewDeck().RemoveCards(knownCards)
		deck.Shuffle()

		// Deal remaining community cards
		dealtCommunity, _ := deck.Deal(remainingCommunity)
		fullCommunity := make([]Card, 0, 5)
		fullCommunity = append(fullCommunity, communityCards...)
		fullCommunity = append(fullCommunity, dealtCommunity...)

		// Evaluate our hand
		ourResult := s.evaluator.EvaluateSeven(holeCards, fullCommunity)

		// Deal and evaluate opponent hands
		ourWin := true
		isTie := false
		for j := 0; j < opponents; j++ {
			oppCards, _ := deck.Deal(2)
			oppResult := s.evaluator.EvaluateSeven(oppCards, fullCommunity)

			cmp := s.evaluator.CompareHands(ourResult, oppResult)
			if cmp < 0 {
				ourWin = false
				isTie = false
				break
			} else if cmp == 0 {
				isTie = true
			}
		}

		if ourWin && !isTie {
			wins++
		} else if isTie && ourWin {
			ties++
		}
	}

	return SimulationResult{
		WinProbability:  float64(wins) / float64(numSimulations),
		TieProbability:  float64(ties) / float64(numSimulations),
		SimulationsRun:  numSimulations,
	}
}
