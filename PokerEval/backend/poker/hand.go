package poker

import "sort"

// HandRank represents the ranking category of a poker hand.
type HandRank int

const (
	HighCard      HandRank = 0
	OnePair       HandRank = 1
	TwoPair       HandRank = 2
	ThreeOfAKind  HandRank = 3
	Straight      HandRank = 4
	Flush         HandRank = 5
	FullHouse     HandRank = 6
	FourOfAKind   HandRank = 7
	StraightFlush HandRank = 8
	RoyalFlush    HandRank = 9
)

var handRankNames = map[HandRank]string{
	HighCard:      "High Card",
	OnePair:       "One Pair",
	TwoPair:       "Two Pair",
	ThreeOfAKind:  "Three of a Kind",
	Straight:      "Straight",
	Flush:         "Flush",
	FullHouse:     "Full House",
	FourOfAKind:   "Four of a Kind",
	StraightFlush: "Straight Flush",
	RoyalFlush:    "Royal Flush",
}

// HandResult contains the result of evaluating a poker hand.
type HandResult struct {
	Rank     HandRank
	RankName string
	Cards    []Card  // The best 5 cards
	Score    []int   // Comparison values: [rank, primary, secondary, kicker1, kicker2, ...]
}

// EvaluateHand evaluates exactly 5 cards and returns a HandResult.
func EvaluateHand(cards []Card) HandResult {
	sorted := make([]Card, len(cards))
	copy(sorted, cards)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Rank > sorted[j].Rank
	})

	isFlush := checkFlush(sorted)
	straight, highCard := checkStraight(sorted)

	if isFlush && straight {
		hand := straightCards(sorted, highCard)
		if highCard == Ace {
			return HandResult{
				Rank:     RoyalFlush,
				RankName: handRankNames[RoyalFlush],
				Cards:    hand,
				Score:    []int{int(RoyalFlush)},
			}
		}
		return HandResult{
			Rank:     StraightFlush,
			RankName: handRankNames[StraightFlush],
			Cards:    hand,
			Score:    []int{int(StraightFlush), int(highCard)},
		}
	}

	groups := groupByRank(sorted)

	if fourKind, kickers := findNOfAKind(groups, 4); fourKind != 0 {
		hand := arrangeCards(sorted, []Rank{fourKind}, kickers[:1])
		return HandResult{
			Rank:     FourOfAKind,
			RankName: handRankNames[FourOfAKind],
			Cards:    hand,
			Score:    []int{int(FourOfAKind), int(fourKind), int(kickers[0])},
		}
	}

	threeKind, _ := findNOfAKind(groups, 3)
	pairs := findPairs(groups)

	if threeKind != 0 && len(pairs) >= 1 {
		hand := arrangeCards(sorted, []Rank{threeKind, pairs[0]}, nil)
		return HandResult{
			Rank:     FullHouse,
			RankName: handRankNames[FullHouse],
			Cards:    hand,
			Score:    []int{int(FullHouse), int(threeKind), int(pairs[0])},
		}
	}

	if isFlush {
		return HandResult{
			Rank:     Flush,
			RankName: handRankNames[Flush],
			Cards:    sorted,
			Score:    []int{int(Flush), int(sorted[0].Rank), int(sorted[1].Rank), int(sorted[2].Rank), int(sorted[3].Rank), int(sorted[4].Rank)},
		}
	}

	if straight {
		hand := straightCards(sorted, highCard)
		return HandResult{
			Rank:     Straight,
			RankName: handRankNames[Straight],
			Cards:    hand,
			Score:    []int{int(Straight), int(highCard)},
		}
	}

	if threeKind != 0 {
		kickers := getKickers(sorted, map[Rank]bool{threeKind: true}, 2)
		hand := arrangeCards(sorted, []Rank{threeKind}, kickers)
		score := []int{int(ThreeOfAKind), int(threeKind)}
		for _, k := range kickers {
			score = append(score, int(k))
		}
		return HandResult{
			Rank:     ThreeOfAKind,
			RankName: handRankNames[ThreeOfAKind],
			Cards:    hand,
			Score:    score,
		}
	}

	if len(pairs) >= 2 {
		kickers := getKickers(sorted, map[Rank]bool{pairs[0]: true, pairs[1]: true}, 1)
		hand := arrangeCards(sorted, []Rank{pairs[0], pairs[1]}, kickers)
		score := []int{int(TwoPair), int(pairs[0]), int(pairs[1])}
		for _, k := range kickers {
			score = append(score, int(k))
		}
		return HandResult{
			Rank:     TwoPair,
			RankName: handRankNames[TwoPair],
			Cards:    hand,
			Score:    score,
		}
	}

	if len(pairs) == 1 {
		kickers := getKickers(sorted, map[Rank]bool{pairs[0]: true}, 3)
		hand := arrangeCards(sorted, []Rank{pairs[0]}, kickers)
		score := []int{int(OnePair), int(pairs[0])}
		for _, k := range kickers {
			score = append(score, int(k))
		}
		return HandResult{
			Rank:     OnePair,
			RankName: handRankNames[OnePair],
			Cards:    hand,
			Score:    score,
		}
	}

	score := []int{int(HighCard)}
	for _, c := range sorted {
		score = append(score, int(c.Rank))
	}
	return HandResult{
		Rank:     HighCard,
		RankName: handRankNames[HighCard],
		Cards:    sorted,
		Score:    score,
	}
}

// BestHand finds the best 5-card hand from hole cards and community cards.
func BestHand(hole []Card, community []Card) HandResult {
	all := make([]Card, 0, len(hole)+len(community))
	all = append(all, hole...)
	all = append(all, community...)

	combos := combinations(all, 5)
	var best HandResult
	first := true

	for _, combo := range combos {
		result := EvaluateHand(combo)
		if first || CompareHands(result, best) > 0 {
			best = result
			first = false
		}
	}
	return best
}

// CompareHands compares two HandResults.
// Returns 1 if h1 wins, -1 if h2 wins, 0 if tie.
func CompareHands(h1, h2 HandResult) int {
	for i := 0; i < len(h1.Score) && i < len(h2.Score); i++ {
		if h1.Score[i] > h2.Score[i] {
			return 1
		}
		if h1.Score[i] < h2.Score[i] {
			return -1
		}
	}
	return 0
}

func checkFlush(sorted []Card) bool {
	suit := sorted[0].Suit
	for _, c := range sorted[1:] {
		if c.Suit != suit {
			return false
		}
	}
	return true
}

func checkStraight(sorted []Card) (bool, Rank) {
	// Normal straight check
	if sorted[0].Rank-sorted[4].Rank == 4 && allUnique(sorted) {
		return true, sorted[0].Rank
	}
	// Wheel (A-2-3-4-5): Ace is high in sorted, so check A,5,4,3,2
	if sorted[0].Rank == Ace && sorted[1].Rank == Five && sorted[2].Rank == Four && sorted[3].Rank == Three && sorted[4].Rank == Two {
		return true, Five // 5-high straight
	}
	return false, 0
}

func allUnique(sorted []Card) bool {
	for i := 1; i < len(sorted); i++ {
		if sorted[i].Rank == sorted[i-1].Rank {
			return false
		}
	}
	return true
}

func straightCards(sorted []Card, highCard Rank) []Card {
	if highCard == Five {
		// Wheel: reorder to 5,4,3,2,A
		result := make([]Card, 0, 5)
		var ace Card
		for _, c := range sorted {
			if c.Rank == Ace {
				ace = c
			} else {
				result = append(result, c)
			}
		}
		result = append(result, ace)
		return result
	}
	return sorted
}

type rankGroup struct {
	rank  Rank
	count int
}

func groupByRank(sorted []Card) []rankGroup {
	groups := []rankGroup{}
	for _, c := range sorted {
		found := false
		for i := range groups {
			if groups[i].rank == c.Rank {
				groups[i].count++
				found = true
				break
			}
		}
		if !found {
			groups = append(groups, rankGroup{c.Rank, 1})
		}
	}
	return groups
}

func findNOfAKind(groups []rankGroup, n int) (Rank, []Rank) {
	var bestRank Rank
	for _, g := range groups {
		if g.count == n && g.rank > bestRank {
			bestRank = g.rank
		}
	}
	if bestRank == 0 {
		return 0, nil
	}
	var kickers []Rank
	for _, g := range groups {
		if g.rank != bestRank {
			kickers = append(kickers, g.rank)
		}
	}
	sort.Slice(kickers, func(i, j int) bool { return kickers[i] > kickers[j] })
	return bestRank, kickers
}

func findPairs(groups []rankGroup) []Rank {
	var pairs []Rank
	for _, g := range groups {
		if g.count == 2 {
			pairs = append(pairs, g.rank)
		}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i] > pairs[j] })
	return pairs
}

func getKickers(sorted []Card, exclude map[Rank]bool, n int) []Rank {
	var kickers []Rank
	for _, c := range sorted {
		if !exclude[c.Rank] && len(kickers) < n {
			kickers = append(kickers, c.Rank)
		}
	}
	return kickers
}

func arrangeCards(sorted []Card, groupRanks []Rank, kickers []Rank) []Card {
	result := make([]Card, 0, 5)
	used := make(map[int]bool)

	// Add grouped cards first (in order of groupRanks)
	for _, r := range groupRanks {
		for i, c := range sorted {
			if !used[i] && c.Rank == r {
				result = append(result, c)
				used[i] = true
			}
		}
	}
	// Add kicker cards
	for _, kr := range kickers {
		for i, c := range sorted {
			if !used[i] && c.Rank == kr {
				result = append(result, c)
				used[i] = true
				break
			}
		}
	}
	return result
}

// combinations generates all C(n,k) combinations of cards.
func combinations(cards []Card, k int) [][]Card {
	var result [][]Card
	n := len(cards)
	indices := make([]int, k)
	for i := range indices {
		indices[i] = i
	}

	for {
		combo := make([]Card, k)
		for i, idx := range indices {
			combo[i] = cards[idx]
		}
		result = append(result, combo)

		// Find rightmost index that can be incremented
		i := k - 1
		for i >= 0 && indices[i] == n-k+i {
			i--
		}
		if i < 0 {
			break
		}
		indices[i]++
		for j := i + 1; j < k; j++ {
			indices[j] = indices[j-1] + 1
		}
	}
	return result
}
