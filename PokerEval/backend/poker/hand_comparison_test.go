package poker

import "testing"

// TestExcelComparisonCases tests all hand comparison cases from the
// "Texas HoldEm Hand comparison test cases.xlsx" spreadsheet.
// Each test uses community cards + two players' hole cards.
func TestExcelComparisonCases(t *testing.T) {
	tests := []struct {
		name      string
		community []string
		hand1     []string
		hand2     []string
		wantRank  HandRank
		wantCmp   int // 1 = hand1 wins, 0 = tie, -1 = hand2 wins
	}{
		// --- High Card ---
		{
			name:      "HighCard_h1_wins_K_vs_Q_kicker",
			community: []string{"D6", "S9", "H4", "S3", "C2"},
			hand1:     []string{"SK", "CA"},
			hand2:     []string{"HA", "SQ"},
			wantRank:  HighCard,
			wantCmp:   1,
		},
		{
			name:      "HighCard_tie_both_AK",
			community: []string{"D6", "S9", "H4", "S3", "C2"},
			hand1:     []string{"SK", "CA"},
			hand2:     []string{"HA", "CK"},
			wantRank:  HighCard,
			wantCmp:   0,
		},
		{
			name:      "HighCard_h1_wins_Q_vs_J",
			community: []string{"D6", "S9", "H4", "H3", "H2"},
			hand1:     []string{"C7", "DQ"},
			hand2:     []string{"C8", "DJ"},
			wantRank:  HighCard,
			wantCmp:   1,
		},
		// --- One Pair ---
		{
			name:      "OnePair_h1_wins_KK_vs_88",
			community: []string{"SK", "HT", "C8", "C7", "D2"},
			hand1:     []string{"DK", "C5"},
			hand2:     []string{"H8", "D5"},
			wantRank:  OnePair,
			wantCmp:   1,
		},
		{
			name:      "OnePair_tie_KK",
			community: []string{"SK", "HT", "C8", "C7", "D2"},
			hand1:     []string{"DK", "C4"},
			hand2:     []string{"HK", "D5"},
			wantRank:  OnePair,
			wantCmp:   0,
		},
		{
			name:      "OnePair_h2_wins_kicker_7_vs_6",
			community: []string{"HA", "DA", "ST", "C9", "D4"},
			hand1:     []string{"D5", "C6"},
			hand2:     []string{"H7", "C2"},
			wantRank:  OnePair,
			wantCmp:   -1,
		},
		// --- Two Pair ---
		{
			name:      "TwoPair_h1_wins_AA66_vs_QQ66",
			community: []string{"SA", "DQ", "CK", "D6", "H6"},
			hand1:     []string{"HA", "C3"},
			hand2:     []string{"CQ", "H4"},
			wantRank:  TwoPair,
			wantCmp:   1,
		},
		{
			name:      "TwoPair_tie_QQ66",
			community: []string{"SA", "DQ", "CK", "D6", "H6"},
			hand1:     []string{"HQ", "C3"},
			hand2:     []string{"SQ", "H4"},
			wantRank:  TwoPair,
			wantCmp:   0,
		},
		{
			name:      "TwoPair_h2_wins_AAKK_vs_QQ66",
			community: []string{"SA", "DQ", "CK", "D6", "H5"},
			hand1:     []string{"HQ", "C6"},
			hand2:     []string{"CA", "HK"},
			wantRank:  TwoPair,
			wantCmp:   -1,
		},
		// --- Three of a Kind ---
		{
			name:      "ThreeOfAKind_h1_wins_JJJ_vs_333",
			community: []string{"SA", "D3", "H2", "C8", "SJ"},
			hand1:     []string{"HJ", "DJ"}, // corrected: Excel had "HJ SJ" but SJ is in community
			hand2:     []string{"C3", "H3"},
			wantRank:  ThreeOfAKind,
			wantCmp:   1,
		},
		{
			name:      "ThreeOfAKind_tie_333",
			community: []string{"SA", "D3", "H3", "C8", "SJ"},
			hand1:     []string{"C3", "S2"},
			hand2:     []string{"S3", "H2"},
			wantRank:  ThreeOfAKind,
			wantCmp:   0,
		},
		{
			name:      "ThreeOfAKind_h2_wins_kicker_K_vs_5",
			community: []string{"HA", "SA", "DA", "H3", "HT"},
			hand1:     []string{"S2", "S5"},
			hand2:     []string{"H2", "SK"},
			wantRank:  ThreeOfAKind,
			wantCmp:   -1,
		},
		// --- Straight ---
		{
			name:      "Straight_h1_wins_7high_vs_6high",
			community: []string{"H3", "S4", "C5", "S6", "HT"},
			hand1:     []string{"D7", "HA"},
			hand2:     []string{"H2", "SA"},
			wantRank:  Straight,
			wantCmp:   1,
		},
		{
			name:      "Straight_tie_7high",
			community: []string{"H3", "S4", "C5", "S6", "HT"},
			hand1:     []string{"D7", "HA"},
			hand2:     []string{"H7", "SA"},
			wantRank:  Straight,
			wantCmp:   0,
		},
		{
			name:      "Straight_h2_wins_6high_vs_wheel",
			community: []string{"H2", "H3", "S4", "C5", "HT"},
			hand1:     []string{"HA", "S3"},
			hand2:     []string{"H6", "SA"},
			wantRank:  Straight,
			wantCmp:   -1,
		},
		// --- Flush ---
		{
			name:      "Flush_h1_wins_Ahigh_vs_Qhigh",
			community: []string{"D3", "D6", "DT", "C5", "HQ"},
			hand1:     []string{"DK", "DA"},
			hand2:     []string{"D2", "DQ"},
			wantRank:  Flush,
			wantCmp:   1,
		},
		{
			name:      "Flush_tie_community_flush",
			community: []string{"D3", "D6", "DT", "DJ", "DK"},
			hand1:     []string{"C3", "HA"},
			hand2:     []string{"S9", "HJ"},
			wantRank:  Flush,
			wantCmp:   0,
		},
		{
			name:      "Flush_h2_wins_Ahigh_vs_Thigh",
			community: []string{"D3", "D6", "DT", "C5", "HQ"},
			hand1:     []string{"D2", "D5"},
			hand2:     []string{"DJ", "DA"},
			wantRank:  Flush,
			wantCmp:   -1,
		},
		// --- Full House ---
		{
			name:      "FullHouse_h1_wins_QQQ_TT_vs_TTT_QQ",
			community: []string{"HQ", "SQ", "HT", "DT", "C3"},
			hand1:     []string{"DQ", "C2"},
			hand2:     []string{"CT", "C4"},
			wantRank:  FullHouse,
			wantCmp:   1,
		},
		{
			name:      "FullHouse_tie_QQQ_AA",
			community: []string{"SA", "HQ", "SQ", "HT", "D8"},
			hand1:     []string{"HA", "DQ"},
			hand2:     []string{"DA", "CQ"},
			wantRank:  FullHouse,
			wantCmp:   0,
		},
		{
			name:      "FullHouse_h2_wins_QQQ_TT_vs_TTT_QQ",
			community: []string{"HQ", "SQ", "HT", "DT", "C3"},
			hand1:     []string{"ST", "C2"},
			hand2:     []string{"CQ", "C4"},
			wantRank:  FullHouse,
			wantCmp:   -1,
		},
		// --- Four of a Kind ---
		{
			name:      "FourOfAKind_h1_wins_kicker_A_vs_K",
			community: []string{"HT", "ST", "CT", "DT", "HK"},
			hand1:     []string{"HA", "S7"},
			hand2:     []string{"DJ", "C5"},
			wantRank:  FourOfAKind,
			wantCmp:   1,
		},
		{
			name:      "FourOfAKind_tie_5555_A",
			community: []string{"S5", "D5", "C5", "H5", "HA"},
			hand1:     []string{"CT", "HT"},
			hand2:     []string{"C4", "SQ"},
			wantRank:  FourOfAKind,
			wantCmp:   0,
		},
		{
			name:      "FourOfAKind_h2_wins_kicker_K_vs_8",
			community: []string{"HT", "ST", "CT", "DT", "S8"},
			hand1:     []string{"C2", "C3"},
			hand2:     []string{"C5", "HK"},
			wantRank:  FourOfAKind,
			wantCmp:   -1,
		},
		// --- Straight Flush ---
		{
			name:      "StraightFlush_h1_wins_7high_vs_6high",
			community: []string{"H3", "H4", "H5", "H6", "HT"},
			hand1:     []string{"H7", "HA"},
			hand2:     []string{"H2", "SA"},
			wantRank:  StraightFlush,
			wantCmp:   1,
		},
		{
			name:      "StraightFlush_tie_community",
			community: []string{"H3", "H4", "H5", "H6", "H7"},
			hand1:     []string{"HA", "ST"},
			hand2:     []string{"CQ", "D6"},
			wantRank:  StraightFlush,
			wantCmp:   0,
		},
		{
			name:      "StraightFlush_h2_wins_Jhigh_vs_Thigh",
			community: []string{"S7", "S8", "S9", "ST", "DK"},
			hand1:     []string{"S6", "C2"},
			hand2:     []string{"SJ", "D5"},
			wantRank:  StraightFlush,
			wantCmp:   -1,
		},
		// --- Royal Flush ---
		{
			name:      "RoyalFlush_tie_community",
			community: []string{"DT", "DJ", "DQ", "DK", "DA"},
			hand1:     []string{"H2", "H3"},
			hand2:     []string{"S2", "S3"},
			wantRank:  RoyalFlush,
			wantCmp:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			community := mustParseCards(tt.community...)
			h1Cards := mustParseCards(tt.hand1...)
			h2Cards := mustParseCards(tt.hand2...)

			result1 := BestHand(h1Cards, community)
			result2 := BestHand(h2Cards, community)

			if result1.Rank != tt.wantRank {
				t.Errorf("Player 1: expected rank %s, got %s", handRankNames[tt.wantRank], result1.RankName)
			}
			if result2.Rank != tt.wantRank {
				t.Errorf("Player 2: expected rank %s, got %s", handRankNames[tt.wantRank], result2.RankName)
			}

			got := CompareHands(result1, result2)
			if got != tt.wantCmp {
				t.Errorf("CompareHands() = %d, want %d (h1: %s %v, h2: %s %v)",
					got, tt.wantCmp, result1.RankName, result1.Score, result2.RankName, result2.Score)
			}
		})
	}
}

// TestExcelPermutationCases tests that card order does not affect comparison.
// These correspond to the "permutation" rows in the Excel spreadsheet.
func TestExcelPermutationCases(t *testing.T) {
	tests := []struct {
		name     string
		hand1    []string
		hand2    []string
		wantRank HandRank
		wantCmp  int
	}{
		// --- High Card permutations ---
		{
			name:     "HighCard_perm_h1_wins",
			hand1:    []string{"D6", "CA", "H4", "SK", "S9"},
			hand2:    []string{"HA", "D6", "SQ", "H4", "S9"},
			wantRank: HighCard,
			wantCmp:  1,
		},
		{
			name:     "HighCard_perm_tie",
			hand1:    []string{"S9", "SK", "CA", "D6", "H4"},
			hand2:    []string{"H4", "HA", "S9", "D6", "SK"},
			wantRank: HighCard,
			wantCmp:  0,
		},
		{
			name:     "HighCard_perm_h1_wins_Q_vs_J",
			hand1:    []string{"H4", "S9", "C7", "D6", "DQ"},
			hand2:    []string{"C8", "D6", "DJ", "S9", "H4"},
			wantRank: HighCard,
			wantCmp:  1,
		},
		// --- One Pair permutations ---
		{
			name:     "OnePair_perm_h1_wins",
			hand1:    []string{"DK", "HT", "C8", "C7", "SK"},
			hand2:    []string{"HT", "H8", "SK", "C7", "C8"},
			wantRank: OnePair,
			wantCmp:  1,
		},
		{
			name:     "OnePair_perm_tie",
			hand1:    []string{"C8", "DK", "SK", "HT", "C7"},
			hand2:    []string{"HK", "C8", "C7", "SK", "HT"},
			wantRank: OnePair,
			wantCmp:  0,
		},
		{
			name:     "OnePair_perm_h2_wins",
			hand1:    []string{"C6", "C9", "ST", "DA", "HA"},
			hand2:    []string{"HA", "DA", "C9", "ST", "H7"},
			wantRank: OnePair,
			wantCmp:  -1,
		},
		// --- Two Pair permutations ---
		{
			name:     "TwoPair_perm_h1_wins",
			hand1:    []string{"CK", "D6", "H6", "HA", "SA"},
			hand2:    []string{"CQ", "DQ", "SA", "D6", "H6"},
			wantRank: TwoPair,
			wantCmp:  1,
		},
		{
			name:     "TwoPair_perm_tie",
			hand1:    []string{"SA", "HQ", "DQ", "D6", "H6"},
			hand2:    []string{"SQ", "DQ", "SA", "D6", "H6"},
			wantRank: TwoPair,
			wantCmp:  0,
		},
		{
			name:     "TwoPair_perm_h2_wins",
			hand1:    []string{"C6", "D6", "HQ", "DQ", "SA"},
			hand2:    []string{"DQ", "HK", "CK", "CA", "SA"},
			wantRank: TwoPair,
			wantCmp:  -1,
		},
		// --- Three of a Kind permutations ---
		{
			name:     "ThreeOfAKind_perm_h1_wins",
			hand1:    []string{"SA", "C8", "HJ", "DJ", "SJ"}, // corrected: Excel had SJ twice
			hand2:    []string{"D3", "SA", "SJ", "H3", "C3"},
			wantRank: ThreeOfAKind,
			wantCmp:  1,
		},
		{
			name:     "ThreeOfAKind_perm_tie",
			hand1:    []string{"D3", "SA", "H3", "SJ", "C3"},
			hand2:    []string{"SA", "D3", "H3", "S3", "SJ"},
			wantRank: ThreeOfAKind,
			wantCmp:  0,
		},
		{
			name:     "ThreeOfAKind_perm_h2_wins",
			hand1:    []string{"HA", "SA", "HT", "S5", "DA"},
			hand2:    []string{"SK", "HA", "SA", "DA", "HT"},
			wantRank: ThreeOfAKind,
			wantCmp:  -1,
		},
		// --- Straight permutations ---
		{
			name:     "Straight_perm_h1_wins",
			hand1:    []string{"S6", "D7", "H3", "S4", "C5"},
			hand2:    []string{"H3", "H2", "C5", "S4", "S6"},
			wantRank: Straight,
			wantCmp:  1,
		},
		{
			name:     "Straight_perm_tie",
			hand1:    []string{"C5", "S6", "D7", "H3", "S4"},
			hand2:    []string{"H3", "S6", "H7", "S4", "C5"},
			wantRank: Straight,
			wantCmp:  0,
		},
		{
			name:     "Straight_perm_h2_wins",
			hand1:    []string{"H2", "H3", "S4", "C5", "HA"},
			hand2:    []string{"H3", "S4", "C5", "H6", "H2"},
			wantRank: Straight,
			wantCmp:  -1,
		},
		// --- Flush permutations ---
		{
			name:     "Flush_perm_h1_wins",
			hand1:    []string{"D3", "D6", "DA", "DT", "DK"},
			hand2:    []string{"D3", "DQ", "D6", "DT", "D2"},
			wantRank: Flush,
			wantCmp:  1,
		},
		{
			name:     "Flush_perm_tie",
			hand1:    []string{"D6", "DT", "DJ", "DK", "D3"},
			hand2:    []string{"D3", "DK", "D6", "DT", "DJ"},
			wantRank: Flush,
			wantCmp:  0,
		},
		{
			name:     "Flush_perm_h2_wins",
			hand1:    []string{"D2", "D5", "D3", "D6", "DT"},
			hand2:    []string{"D3", "DJ", "DA", "D6", "DT"},
			wantRank: Flush,
			wantCmp:  -1,
		},
		// --- Full House permutations ---
		{
			name:     "FullHouse_perm_h1_wins",
			hand1:    []string{"HQ", "HT", "DT", "SQ", "DQ"},
			hand2:    []string{"SQ", "HT", "HQ", "DT", "CT"},
			wantRank: FullHouse,
			wantCmp:  1,
		},
		{
			name:     "FullHouse_perm_tie",
			hand1:    []string{"DQ", "HQ", "SQ", "HA", "SA"},
			hand2:    []string{"DA", "HQ", "SQ", "SA", "CQ"},
			wantRank: FullHouse,
			wantCmp:  0,
		},
		{
			name:     "FullHouse_perm_h2_wins",
			hand1:    []string{"HT", "DT", "ST", "HQ", "SQ"},
			hand2:    []string{"HQ", "HT", "SQ", "DT", "CQ"},
			wantRank: FullHouse,
			wantCmp:  -1,
		},
		// --- Four of a Kind permutations ---
		{
			name:     "FourOfAKind_perm_h1_wins",
			hand1:    []string{"HT", "HA", "ST", "CT", "DT"},
			hand2:    []string{"ST", "CT", "DT", "HK", "HT"},
			wantRank: FourOfAKind,
			wantCmp:  1,
		},
		{
			name:     "FourOfAKind_perm_tie",
			hand1:    []string{"HA", "S5", "D5", "C5", "H5"},
			hand2:    []string{"S5", "D5", "C5", "H5", "HA"},
			wantRank: FourOfAKind,
			wantCmp:  0,
		},
		{
			name:     "FourOfAKind_perm_h2_wins",
			hand1:    []string{"CT", "DT", "S8", "HT", "ST"},
			hand2:    []string{"CT", "DT", "HK", "HT", "ST"},
			wantRank: FourOfAKind,
			wantCmp:  -1,
		},
		// --- Straight Flush permutations ---
		{
			name:     "StraightFlush_perm_h1_wins",
			hand1:    []string{"H3", "H4", "H5", "H7", "H6"},
			hand2:    []string{"H4", "H5", "H2", "H3", "H6"},
			wantRank: StraightFlush,
			wantCmp:  1,
		},
		{
			name:     "StraightFlush_perm_tie",
			hand1:    []string{"H7", "H6", "H4", "H3", "H5"},
			hand2:    []string{"H3", "H7", "H4", "H5", "H6"},
			wantRank: StraightFlush,
			wantCmp:  0,
		},
		{
			name:     "StraightFlush_perm_h2_wins",
			hand1:    []string{"S6", "ST", "S7", "S8", "S9"},
			hand2:    []string{"S7", "S8", "SJ", "S9", "ST"},
			wantRank: StraightFlush,
			wantCmp:  -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h1 := EvaluateHand(mustParseCards(tt.hand1...))
			h2 := EvaluateHand(mustParseCards(tt.hand2...))

			if h1.Rank != tt.wantRank {
				t.Errorf("Hand 1: expected rank %s, got %s (score: %v)", handRankNames[tt.wantRank], h1.RankName, h1.Score)
			}
			if h2.Rank != tt.wantRank {
				t.Errorf("Hand 2: expected rank %s, got %s (score: %v)", handRankNames[tt.wantRank], h2.RankName, h2.Score)
			}

			got := CompareHands(h1, h2)
			if got != tt.wantCmp {
				t.Errorf("CompareHands() = %d, want %d (h1: %s %v, h2: %s %v)",
					got, tt.wantCmp, h1.RankName, h1.Score, h2.RankName, h2.Score)
			}
		})
	}
}
