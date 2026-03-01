package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
)

// TestExcelCompareOutput verifies the full /compare JSON response against
// the expected output from "Texas HoldEm Hand comparison test cases.xlsx".
// Checks: rank names, best hand card ranks, and winner value.
func TestExcelCompareOutput(t *testing.T) {
	tests := []struct {
		name           string
		community      []string
		hand1          []string
		hand2          []string
		wantRank1      string
		wantRank2      string
		wantBestRanks1 []int // expected card rank values (sorted desc)
		wantBestRanks2 []int
		wantWinner     int // 1 = player1, 0 = tie, 2 = player2
	}{
		// --- High Card ---
		{
			name: "HighCard_h1_wins", community: []string{"D6", "S9", "H4", "S3", "C2"},
			hand1: []string{"SK", "CA"}, hand2: []string{"HA", "SQ"},
			wantRank1: "High Card", wantRank2: "High Card",
			wantBestRanks1: []int{14, 13, 9, 6, 4}, wantBestRanks2: []int{14, 12, 9, 6, 4},
			wantWinner: 1,
		},
		{
			name: "HighCard_tie", community: []string{"D6", "S9", "H4", "S3", "C2"},
			hand1: []string{"SK", "CA"}, hand2: []string{"HA", "CK"},
			wantRank1: "High Card", wantRank2: "High Card",
			wantBestRanks1: []int{14, 13, 9, 6, 4}, wantBestRanks2: []int{14, 13, 9, 6, 4},
			wantWinner: 0,
		},
		{
			name: "HighCard_h1_wins_Q_vs_J", community: []string{"D6", "S9", "H4", "H3", "H2"},
			hand1: []string{"C7", "DQ"}, hand2: []string{"C8", "DJ"},
			wantRank1: "High Card", wantRank2: "High Card",
			wantBestRanks1: []int{12, 9, 7, 6, 4}, wantBestRanks2: []int{11, 9, 8, 6, 4},
			wantWinner: 1,
		},
		// --- One Pair ---
		{
			name: "OnePair_h1_wins", community: []string{"SK", "HT", "C8", "C7", "D2"},
			hand1: []string{"DK", "C5"}, hand2: []string{"H8", "D5"},
			wantRank1: "One Pair", wantRank2: "One Pair",
			wantBestRanks1: []int{13, 13, 10, 8, 7}, wantBestRanks2: []int{13, 10, 8, 8, 7},
			wantWinner: 1,
		},
		{
			name: "OnePair_tie", community: []string{"SK", "HT", "C8", "C7", "D2"},
			hand1: []string{"DK", "C4"}, hand2: []string{"HK", "D5"},
			wantRank1: "One Pair", wantRank2: "One Pair",
			wantBestRanks1: []int{13, 13, 10, 8, 7}, wantBestRanks2: []int{13, 13, 10, 8, 7},
			wantWinner: 0,
		},
		{
			name: "OnePair_h2_wins", community: []string{"HA", "DA", "ST", "C9", "D4"},
			hand1: []string{"D5", "C6"}, hand2: []string{"H7", "C2"},
			wantRank1: "One Pair", wantRank2: "One Pair",
			wantBestRanks1: []int{14, 14, 10, 9, 6}, wantBestRanks2: []int{14, 14, 10, 9, 7},
			wantWinner: 2,
		},
		// --- Two Pair ---
		{
			name: "TwoPair_h1_wins", community: []string{"SA", "DQ", "CK", "D6", "H6"},
			hand1: []string{"HA", "C3"}, hand2: []string{"CQ", "H4"},
			wantRank1: "Two Pair", wantRank2: "Two Pair",
			wantBestRanks1: []int{14, 14, 13, 6, 6}, wantBestRanks2: []int{14, 12, 12, 6, 6},
			wantWinner: 1,
		},
		{
			name: "TwoPair_tie", community: []string{"SA", "DQ", "CK", "D6", "H6"},
			hand1: []string{"HQ", "C3"}, hand2: []string{"SQ", "H4"},
			wantRank1: "Two Pair", wantRank2: "Two Pair",
			wantBestRanks1: []int{14, 12, 12, 6, 6}, wantBestRanks2: []int{14, 12, 12, 6, 6},
			wantWinner: 0,
		},
		{
			name: "TwoPair_h2_wins", community: []string{"SA", "DQ", "CK", "D6", "H5"},
			hand1: []string{"HQ", "C6"}, hand2: []string{"CA", "HK"},
			wantRank1: "Two Pair", wantRank2: "Two Pair",
			wantBestRanks1: []int{14, 12, 12, 6, 6}, wantBestRanks2: []int{14, 14, 13, 13, 12},
			wantWinner: 2,
		},
		// --- Three of a Kind ---
		{
			name: "ThreeOfAKind_h1_wins", community: []string{"SA", "D3", "H2", "C8", "SJ"},
			hand1: []string{"HJ", "DJ"}, hand2: []string{"C3", "H3"},
			wantRank1: "Three of a Kind", wantRank2: "Three of a Kind",
			wantBestRanks1: []int{14, 11, 11, 11, 8}, wantBestRanks2: []int{14, 11, 3, 3, 3},
			wantWinner: 1,
		},
		{
			name: "ThreeOfAKind_tie", community: []string{"SA", "D3", "H3", "C8", "SJ"},
			hand1: []string{"C3", "S2"}, hand2: []string{"S3", "H2"},
			wantRank1: "Three of a Kind", wantRank2: "Three of a Kind",
			wantBestRanks1: []int{14, 11, 3, 3, 3}, wantBestRanks2: []int{14, 11, 3, 3, 3},
			wantWinner: 0,
		},
		{
			name: "ThreeOfAKind_h2_wins", community: []string{"HA", "SA", "DA", "H3", "HT"},
			hand1: []string{"S2", "S5"}, hand2: []string{"H2", "SK"},
			wantRank1: "Three of a Kind", wantRank2: "Three of a Kind",
			wantBestRanks1: []int{14, 14, 14, 10, 5}, wantBestRanks2: []int{14, 14, 14, 13, 10},
			wantWinner: 2,
		},
		// --- Straight ---
		{
			name: "Straight_h1_wins", community: []string{"H3", "S4", "C5", "S6", "HT"},
			hand1: []string{"D7", "HA"}, hand2: []string{"H2", "SA"},
			wantRank1: "Straight", wantRank2: "Straight",
			wantBestRanks1: []int{7, 6, 5, 4, 3}, wantBestRanks2: []int{6, 5, 4, 3, 2},
			wantWinner: 1,
		},
		{
			name: "Straight_tie", community: []string{"H3", "S4", "C5", "S6", "HT"},
			hand1: []string{"D7", "HA"}, hand2: []string{"H7", "SA"},
			wantRank1: "Straight", wantRank2: "Straight",
			wantBestRanks1: []int{7, 6, 5, 4, 3}, wantBestRanks2: []int{7, 6, 5, 4, 3},
			wantWinner: 0,
		},
		{
			name: "Straight_h2_wins_wheel", community: []string{"H2", "H3", "S4", "C5", "HT"},
			hand1: []string{"HA", "S3"}, hand2: []string{"H6", "SA"},
			wantRank1: "Straight", wantRank2: "Straight",
			wantBestRanks1: []int{14, 5, 4, 3, 2}, wantBestRanks2: []int{6, 5, 4, 3, 2},
			wantWinner: 2,
		},
		// --- Flush ---
		{
			name: "Flush_h1_wins", community: []string{"D3", "D6", "DT", "C5", "HQ"},
			hand1: []string{"DK", "DA"}, hand2: []string{"D2", "DQ"},
			wantRank1: "Flush", wantRank2: "Flush",
			wantBestRanks1: []int{14, 13, 10, 6, 3}, wantBestRanks2: []int{12, 10, 6, 3, 2},
			wantWinner: 1,
		},
		{
			name: "Flush_tie", community: []string{"D3", "D6", "DT", "DJ", "DK"},
			hand1: []string{"C3", "HA"}, hand2: []string{"S9", "HJ"},
			wantRank1: "Flush", wantRank2: "Flush",
			wantBestRanks1: []int{13, 11, 10, 6, 3}, wantBestRanks2: []int{13, 11, 10, 6, 3},
			wantWinner: 0,
		},
		{
			name: "Flush_h2_wins", community: []string{"D3", "D6", "DT", "C5", "HQ"},
			hand1: []string{"D2", "D5"}, hand2: []string{"DJ", "DA"},
			wantRank1: "Flush", wantRank2: "Flush",
			wantBestRanks1: []int{10, 6, 5, 3, 2}, wantBestRanks2: []int{14, 11, 10, 6, 3},
			wantWinner: 2,
		},
		// --- Full House ---
		{
			name: "FullHouse_h1_wins", community: []string{"HQ", "SQ", "HT", "DT", "C3"},
			hand1: []string{"DQ", "C2"}, hand2: []string{"CT", "C4"},
			wantRank1: "Full House", wantRank2: "Full House",
			wantBestRanks1: []int{12, 12, 12, 10, 10}, wantBestRanks2: []int{12, 12, 10, 10, 10},
			wantWinner: 1,
		},
		{
			name: "FullHouse_tie", community: []string{"SA", "HQ", "SQ", "HT", "D8"},
			hand1: []string{"HA", "DQ"}, hand2: []string{"DA", "CQ"},
			wantRank1: "Full House", wantRank2: "Full House",
			wantBestRanks1: []int{14, 14, 12, 12, 12}, wantBestRanks2: []int{14, 14, 12, 12, 12},
			wantWinner: 0,
		},
		{
			name: "FullHouse_h2_wins", community: []string{"HQ", "SQ", "HT", "DT", "C3"},
			hand1: []string{"ST", "C2"}, hand2: []string{"CQ", "C4"},
			wantRank1: "Full House", wantRank2: "Full House",
			wantBestRanks1: []int{12, 12, 10, 10, 10}, wantBestRanks2: []int{12, 12, 12, 10, 10},
			wantWinner: 2,
		},
		// --- Four of a Kind ---
		{
			name: "FourOfAKind_h1_wins", community: []string{"HT", "ST", "CT", "DT", "HK"},
			hand1: []string{"HA", "S7"}, hand2: []string{"DJ", "C5"},
			wantRank1: "Four of a Kind", wantRank2: "Four of a Kind",
			wantBestRanks1: []int{14, 10, 10, 10, 10}, wantBestRanks2: []int{13, 10, 10, 10, 10},
			wantWinner: 1,
		},
		{
			name: "FourOfAKind_tie", community: []string{"S5", "D5", "C5", "H5", "HA"},
			hand1: []string{"CT", "HT"}, hand2: []string{"C4", "SQ"},
			wantRank1: "Four of a Kind", wantRank2: "Four of a Kind",
			wantBestRanks1: []int{14, 5, 5, 5, 5}, wantBestRanks2: []int{14, 5, 5, 5, 5},
			wantWinner: 0,
		},
		{
			name: "FourOfAKind_h2_wins", community: []string{"HT", "ST", "CT", "DT", "S8"},
			hand1: []string{"C2", "C3"}, hand2: []string{"C5", "HK"},
			wantRank1: "Four of a Kind", wantRank2: "Four of a Kind",
			wantBestRanks1: []int{10, 10, 10, 10, 8}, wantBestRanks2: []int{13, 10, 10, 10, 10},
			wantWinner: 2,
		},
		// --- Straight Flush ---
		{
			name: "StraightFlush_h1_wins", community: []string{"H3", "H4", "H5", "H6", "HT"},
			hand1: []string{"H7", "HA"}, hand2: []string{"H2", "SA"},
			wantRank1: "Straight Flush", wantRank2: "Straight Flush",
			wantBestRanks1: []int{7, 6, 5, 4, 3}, wantBestRanks2: []int{6, 5, 4, 3, 2},
			wantWinner: 1,
		},
		{
			name: "StraightFlush_tie", community: []string{"H3", "H4", "H5", "H6", "H7"},
			hand1: []string{"HA", "ST"}, hand2: []string{"CQ", "D6"},
			wantRank1: "Straight Flush", wantRank2: "Straight Flush",
			wantBestRanks1: []int{7, 6, 5, 4, 3}, wantBestRanks2: []int{7, 6, 5, 4, 3},
			wantWinner: 0,
		},
		{
			name: "StraightFlush_h2_wins", community: []string{"S7", "S8", "S9", "ST", "DK"},
			hand1: []string{"S6", "C2"}, hand2: []string{"SJ", "D5"},
			wantRank1: "Straight Flush", wantRank2: "Straight Flush",
			wantBestRanks1: []int{10, 9, 8, 7, 6}, wantBestRanks2: []int{11, 10, 9, 8, 7},
			wantWinner: 2,
		},
		// --- Royal Flush ---
		{
			name: "RoyalFlush_tie", community: []string{"DT", "DJ", "DQ", "DK", "DA"},
			hand1: []string{"H2", "H3"}, hand2: []string{"S2", "S3"},
			wantRank1: "Royal Flush", wantRank2: "Royal Flush",
			wantBestRanks1: []int{14, 13, 12, 11, 10}, wantBestRanks2: []int{14, 13, 12, 11, 10},
			wantWinner: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqBody := compareRequest{
				Hand1:     tt.hand1,
				Hand2:     tt.hand2,
				Community: tt.community,
			}
			body, _ := json.Marshal(reqBody)

			req := httptest.NewRequest(http.MethodPost, "/compare", bytes.NewReader(body))
			w := httptest.NewRecorder()
			handleCompare(w, req)

			if w.Code != http.StatusOK {
				t.Fatalf("HTTP %d: %s", w.Code, w.Body.String())
			}

			var resp compareResponse
			json.NewDecoder(w.Body).Decode(&resp)

			// Check rank names
			if resp.Player1.Rank != tt.wantRank1 {
				t.Errorf("Player1 rank = %q, want %q", resp.Player1.Rank, tt.wantRank1)
			}
			if resp.Player2.Rank != tt.wantRank2 {
				t.Errorf("Player2 rank = %q, want %q", resp.Player2.Rank, tt.wantRank2)
			}

			// Check best hand card ranks (sorted desc, ignoring suits)
			gotRanks1 := cardRankValues(resp.Player1.BestHand)
			gotRanks2 := cardRankValues(resp.Player2.BestHand)

			if !equalIntSlice(gotRanks1, tt.wantBestRanks1) {
				t.Errorf("Player1 bestHand ranks = %v (cards %v), want %v",
					gotRanks1, resp.Player1.BestHand, tt.wantBestRanks1)
			}
			if !equalIntSlice(gotRanks2, tt.wantBestRanks2) {
				t.Errorf("Player2 bestHand ranks = %v (cards %v), want %v",
					gotRanks2, resp.Player2.BestHand, tt.wantBestRanks2)
			}

			// Check best hand has exactly 5 cards
			if len(resp.Player1.BestHand) != 5 {
				t.Errorf("Player1 bestHand has %d cards, want 5", len(resp.Player1.BestHand))
			}
			if len(resp.Player2.BestHand) != 5 {
				t.Errorf("Player2 bestHand has %d cards, want 5", len(resp.Player2.BestHand))
			}

			// Check winner
			if resp.Winner != tt.wantWinner {
				t.Errorf("Winner = %d, want %d", resp.Winner, tt.wantWinner)
			}
		})
	}
}

// cardRankValues extracts rank values from card strings and returns sorted desc.
func cardRankValues(cards []string) []int {
	rankMap := map[byte]int{
		'2': 2, '3': 3, '4': 4, '5': 5, '6': 6, '7': 7,
		'8': 8, '9': 9, 'T': 10, 'J': 11, 'Q': 12, 'K': 13, 'A': 14,
	}
	vals := make([]int, len(cards))
	for i, c := range cards {
		if len(c) == 2 {
			vals[i] = rankMap[c[1]]
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(vals)))
	return vals
}

func equalIntSlice(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
