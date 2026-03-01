package poker

import (
	"math"
	"testing"
)

func TestSimulatePocketAces(t *testing.T) {
	hole := mustParseCards("HA", "DA")
	result := Simulate(hole, nil, 2, 5000)

	// Pocket aces heads-up should win ~85% of the time
	if result.WinProbability < 0.70 || result.WinProbability > 0.95 {
		t.Errorf("Pocket aces win probability %.4f outside expected range [0.70, 0.95]", result.WinProbability)
	}
	if result.Simulations != 5000 {
		t.Errorf("Expected 5000 simulations, got %d", result.Simulations)
	}

	// Probabilities should sum to 1
	total := result.WinProbability + result.TieProbability + result.LossProbability
	if math.Abs(total-1.0) > 0.001 {
		t.Errorf("Probabilities sum to %.4f, expected ~1.0", total)
	}
}

func TestSimulateWithCommunity(t *testing.T) {
	hole := mustParseCards("HA", "HK")
	community := mustParseCards("HQ", "HJ", "HT")

	// Already have a royal flush on the flop
	result := Simulate(hole, community, 2, 1000)

	// Should win nearly 100% of the time (can only tie with same royal in different suits, which is impossible here)
	if result.WinProbability < 0.99 {
		t.Errorf("Royal flush draw win probability %.4f should be nearly 1.0", result.WinProbability)
	}
}

func TestSimulateMultiplePlayers(t *testing.T) {
	hole := mustParseCards("HA", "DA")
	result := Simulate(hole, nil, 6, 3000)

	// With more players, win probability decreases
	if result.WinProbability > 0.80 {
		t.Errorf("Pocket aces 6-player win probability %.4f seems too high", result.WinProbability)
	}
	if result.WinProbability < 0.30 {
		t.Errorf("Pocket aces 6-player win probability %.4f seems too low", result.WinProbability)
	}
}

func TestSimulateProbabilitiesSumToOne(t *testing.T) {
	hole := mustParseCards("S7", "D2")
	result := Simulate(hole, nil, 4, 2000)

	total := result.WinProbability + result.TieProbability + result.LossProbability
	if math.Abs(total-1.0) > 0.001 {
		t.Errorf("Probabilities sum to %.4f, expected ~1.0", total)
	}
}
