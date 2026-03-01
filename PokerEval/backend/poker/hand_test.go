package poker

import "testing"

func mustParseCards(strs ...string) []Card {
	cards, err := ParseCards(strs)
	if err != nil {
		panic(err)
	}
	return cards
}

func TestEvaluateRoyalFlush(t *testing.T) {
	cards := mustParseCards("HA", "HK", "HQ", "HJ", "HT")
	result := EvaluateHand(cards)
	if result.Rank != RoyalFlush {
		t.Errorf("Expected Royal Flush, got %s", result.RankName)
	}
}

func TestEvaluateStraightFlush(t *testing.T) {
	cards := mustParseCards("H9", "H8", "H7", "H6", "H5")
	result := EvaluateHand(cards)
	if result.Rank != StraightFlush {
		t.Errorf("Expected Straight Flush, got %s", result.RankName)
	}
}

func TestEvaluateStraightFlushWheel(t *testing.T) {
	cards := mustParseCards("HA", "H2", "H3", "H4", "H5")
	result := EvaluateHand(cards)
	if result.Rank != StraightFlush {
		t.Errorf("Expected Straight Flush (wheel), got %s", result.RankName)
	}
	// 5-high straight flush, not ace-high
	if result.Score[1] != int(Five) {
		t.Errorf("Expected 5-high straight flush, got score %v", result.Score)
	}
}

func TestEvaluateFourOfAKind(t *testing.T) {
	cards := mustParseCards("HA", "DA", "CA", "SA", "HK")
	result := EvaluateHand(cards)
	if result.Rank != FourOfAKind {
		t.Errorf("Expected Four of a Kind, got %s", result.RankName)
	}
}

func TestEvaluateFullHouse(t *testing.T) {
	cards := mustParseCards("HA", "DA", "CA", "HK", "DK")
	result := EvaluateHand(cards)
	if result.Rank != FullHouse {
		t.Errorf("Expected Full House, got %s", result.RankName)
	}
}

func TestEvaluateFlush(t *testing.T) {
	cards := mustParseCards("HA", "HK", "H9", "H7", "H2")
	result := EvaluateHand(cards)
	if result.Rank != Flush {
		t.Errorf("Expected Flush, got %s", result.RankName)
	}
}

func TestEvaluateStraight(t *testing.T) {
	cards := mustParseCards("HA", "DK", "CQ", "SJ", "HT")
	result := EvaluateHand(cards)
	if result.Rank != Straight {
		t.Errorf("Expected Straight, got %s", result.RankName)
	}
}

func TestEvaluateStraightWheel(t *testing.T) {
	cards := mustParseCards("HA", "D2", "C3", "S4", "H5")
	result := EvaluateHand(cards)
	if result.Rank != Straight {
		t.Errorf("Expected Straight (wheel), got %s", result.RankName)
	}
	if result.Score[1] != int(Five) {
		t.Errorf("Expected 5-high straight, got score %v", result.Score)
	}
}

func TestEvaluateThreeOfAKind(t *testing.T) {
	cards := mustParseCards("HA", "DA", "CA", "HK", "H9")
	result := EvaluateHand(cards)
	if result.Rank != ThreeOfAKind {
		t.Errorf("Expected Three of a Kind, got %s", result.RankName)
	}
}

func TestEvaluateTwoPair(t *testing.T) {
	cards := mustParseCards("HA", "DA", "HK", "DK", "H9")
	result := EvaluateHand(cards)
	if result.Rank != TwoPair {
		t.Errorf("Expected Two Pair, got %s", result.RankName)
	}
}

func TestEvaluateOnePair(t *testing.T) {
	cards := mustParseCards("HA", "DA", "HK", "H9", "H7")
	result := EvaluateHand(cards)
	if result.Rank != OnePair {
		t.Errorf("Expected One Pair, got %s", result.RankName)
	}
}

func TestEvaluateHighCard(t *testing.T) {
	cards := mustParseCards("HA", "DK", "C9", "S7", "H2")
	result := EvaluateHand(cards)
	if result.Rank != HighCard {
		t.Errorf("Expected High Card, got %s", result.RankName)
	}
}

func TestBestHandRoyalFlush(t *testing.T) {
	hole := mustParseCards("HA", "HK")
	community := mustParseCards("HQ", "HJ", "HT", "S2", "D5")
	result := BestHand(hole, community)
	if result.Rank != RoyalFlush {
		t.Errorf("Expected Royal Flush, got %s", result.RankName)
	}
	if len(result.Cards) != 5 {
		t.Errorf("Expected 5 cards, got %d", len(result.Cards))
	}
}

func TestBestHandFullHouseFromSeven(t *testing.T) {
	hole := mustParseCards("HA", "DA")
	community := mustParseCards("CA", "HK", "DK", "S3", "D7")
	result := BestHand(hole, community)
	if result.Rank != FullHouse {
		t.Errorf("Expected Full House, got %s", result.RankName)
	}
}

func TestCompareHands(t *testing.T) {
	// Royal flush vs straight
	rf := EvaluateHand(mustParseCards("HA", "HK", "HQ", "HJ", "HT"))
	st := EvaluateHand(mustParseCards("DA", "CK", "HQ", "SJ", "HT"))
	if CompareHands(rf, st) != 1 {
		t.Error("Royal Flush should beat Straight")
	}
	if CompareHands(st, rf) != -1 {
		t.Error("Straight should lose to Royal Flush")
	}
}

func TestCompareHandsTie(t *testing.T) {
	h1 := EvaluateHand(mustParseCards("HA", "DK", "C9", "S7", "H2"))
	h2 := EvaluateHand(mustParseCards("SA", "CK", "D9", "H7", "S2"))
	if CompareHands(h1, h2) != 0 {
		t.Error("Identical ranks should tie")
	}
}

func TestCompareHandsTiebreaker(t *testing.T) {
	// Pair of Aces with King kicker vs Pair of Aces with Queen kicker
	h1 := EvaluateHand(mustParseCards("HA", "DA", "HK", "H9", "H7"))
	h2 := EvaluateHand(mustParseCards("SA", "CA", "HQ", "H9", "H7"))
	if CompareHands(h1, h2) != 1 {
		t.Error("Pair of Aces with King kicker should beat Pair of Aces with Queen kicker")
	}
}

func TestCompareFullHouseTiebreaker(t *testing.T) {
	// Full house: Kings over Aces vs Queens over Aces
	h1 := EvaluateHand(mustParseCards("HK", "DK", "CK", "HA", "DA"))
	h2 := EvaluateHand(mustParseCards("HQ", "DQ", "CQ", "HA", "DA"))
	if CompareHands(h1, h2) != 1 {
		t.Error("Kings full should beat Queens full")
	}
}

func TestCombinations(t *testing.T) {
	cards := mustParseCards("HA", "HK", "HQ", "HJ", "HT", "H9", "H8")
	combos := combinations(cards, 5)
	// C(7,5) = 21
	if len(combos) != 21 {
		t.Errorf("Expected 21 combinations, got %d", len(combos))
	}
}

func TestBestHandPicksBestFromSeven(t *testing.T) {
	// Two pair on board, but player has trips
	hole := mustParseCards("HA", "DA")
	community := mustParseCards("CA", "HK", "D9", "S3", "D2")
	result := BestHand(hole, community)
	if result.Rank != ThreeOfAKind {
		t.Errorf("Expected Three of a Kind, got %s", result.RankName)
	}
}
