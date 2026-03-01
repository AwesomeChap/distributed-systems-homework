package poker

import "fmt"

// Suit represents a card suit.
type Suit byte

const (
	Hearts   Suit = 'H'
	Diamonds Suit = 'D'
	Clubs    Suit = 'C'
	Spades   Suit = 'S'
)

// Rank represents a card rank with numeric value for comparison.
type Rank byte

const (
	Two   Rank = 2
	Three Rank = 3
	Four  Rank = 4
	Five  Rank = 5
	Six   Rank = 6
	Seven Rank = 7
	Eight Rank = 8
	Nine  Rank = 9
	Ten   Rank = 10
	Jack  Rank = 11
	Queen Rank = 12
	King  Rank = 13
	Ace   Rank = 14
)

// Card represents a playing card with a suit and rank.
type Card struct {
	Suit Suit
	Rank Rank
}

var suitChars = map[byte]Suit{
	'H': Hearts,
	'D': Diamonds,
	'C': Clubs,
	'S': Spades,
}

var rankChars = map[byte]Rank{
	'2': Two,
	'3': Three,
	'4': Four,
	'5': Five,
	'6': Six,
	'7': Seven,
	'8': Eight,
	'9': Nine,
	'T': Ten,
	'J': Jack,
	'Q': Queen,
	'K': King,
	'A': Ace,
}

var rankToChar = map[Rank]byte{
	Two: '2', Three: '3', Four: '4', Five: '5', Six: '6',
	Seven: '7', Eight: '8', Nine: '9', Ten: 'T',
	Jack: 'J', Queen: 'Q', King: 'K', Ace: 'A',
}

// ParseCard parses a 2-character string into a Card.
// Format: {Suit}{Rank}, e.g. "HA" = Heart-Ace, "S7" = Spade-7.
func ParseCard(s string) (Card, error) {
	if len(s) != 2 {
		return Card{}, fmt.Errorf("invalid card %q: must be exactly 2 characters", s)
	}
	suit, ok := suitChars[s[0]]
	if !ok {
		return Card{}, fmt.Errorf("invalid suit %q in card %q: must be H, D, C, or S", s[0], s)
	}
	rank, ok := rankChars[s[1]]
	if !ok {
		return Card{}, fmt.Errorf("invalid rank %q in card %q: must be 2-9, T, J, Q, K, or A", s[1], s)
	}
	return Card{Suit: suit, Rank: rank}, nil
}

// ParseCards parses a slice of card strings into Cards.
func ParseCards(strs []string) ([]Card, error) {
	cards := make([]Card, len(strs))
	for i, s := range strs {
		c, err := ParseCard(s)
		if err != nil {
			return nil, err
		}
		cards[i] = c
	}
	return cards, nil
}

// String returns the 2-character string representation of a Card.
func (c Card) String() string {
	return string([]byte{byte(c.Suit), rankToChar[c.Rank]})
}

// CardsToStrings converts a slice of Cards to their string representations.
func CardsToStrings(cards []Card) []string {
	strs := make([]string, len(cards))
	for i, c := range cards {
		strs[i] = c.String()
	}
	return strs
}

// NewDeck creates a standard 52-card deck.
func NewDeck() []Card {
	suits := []Suit{Hearts, Diamonds, Clubs, Spades}
	ranks := []Rank{Two, Three, Four, Five, Six, Seven, Eight, Nine, Ten, Jack, Queen, King, Ace}
	deck := make([]Card, 0, 52)
	for _, s := range suits {
		for _, r := range ranks {
			deck = append(deck, Card{Suit: s, Rank: r})
		}
	}
	return deck
}

// ContainsCard checks if a card is in a slice of cards.
func ContainsCard(cards []Card, c Card) bool {
	for _, card := range cards {
		if card == c {
			return true
		}
	}
	return false
}

// HasDuplicates checks if there are duplicate cards in a slice.
func HasDuplicates(cards []Card) bool {
	seen := make(map[Card]bool, len(cards))
	for _, c := range cards {
		if seen[c] {
			return true
		}
		seen[c] = true
	}
	return false
}
