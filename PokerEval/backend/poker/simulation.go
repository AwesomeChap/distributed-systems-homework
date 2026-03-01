package poker

import (
	"math/rand"
)

// SimResult holds the result of a Monte-Carlo simulation.
type SimResult struct {
	WinProbability  float64
	TieProbability  float64
	LossProbability float64
	Simulations     int
}

// Simulate runs a Monte-Carlo simulation to estimate win/tie/loss probabilities.
func Simulate(hole []Card, community []Card, numPlayers int, numSimulations int) SimResult {
	wins, ties, losses := 0, 0, 0

	// Build the set of known cards
	known := make([]Card, 0, len(hole)+len(community))
	known = append(known, hole...)
	known = append(known, community...)

	for i := 0; i < numSimulations; i++ {
		// Build a deck without the known cards
		deck := remainingDeck(known)

		// Shuffle the remaining deck
		rand.Shuffle(len(deck), func(a, b int) {
			deck[a], deck[b] = deck[b], deck[a]
		})

		idx := 0

		// Fill community cards to 5
		simCommunity := make([]Card, len(community), 5)
		copy(simCommunity, community)
		for len(simCommunity) < 5 {
			simCommunity = append(simCommunity, deck[idx])
			idx++
		}

		// Evaluate our hand
		ourResult := BestHand(hole, simCommunity)

		// Deal opponent hands and evaluate
		ourWins := true
		anyTie := false

		for p := 1; p < numPlayers; p++ {
			oppHole := []Card{deck[idx], deck[idx+1]}
			idx += 2

			oppResult := BestHand(oppHole, simCommunity)
			cmp := CompareHands(ourResult, oppResult)

			if cmp < 0 {
				ourWins = false
				anyTie = false
				break
			} else if cmp == 0 {
				anyTie = true
			}
		}

		if !ourWins {
			losses++
		} else if anyTie {
			ties++
		} else {
			wins++
		}
	}

	return SimResult{
		WinProbability:  float64(wins) / float64(numSimulations),
		TieProbability:  float64(ties) / float64(numSimulations),
		LossProbability: float64(losses) / float64(numSimulations),
		Simulations:     numSimulations,
	}
}

func remainingDeck(exclude []Card) []Card {
	deck := NewDeck()
	remaining := make([]Card, 0, len(deck)-len(exclude))
	for _, c := range deck {
		if !ContainsCard(exclude, c) {
			remaining = append(remaining, c)
		}
	}
	return remaining
}
