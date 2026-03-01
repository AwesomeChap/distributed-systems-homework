package poker

import "testing"

func TestParseCard(t *testing.T) {
	tests := []struct {
		input   string
		want    Card
		wantErr bool
	}{
		{"HA", Card{Hearts, Ace}, false},
		{"S7", Card{Spades, Seven}, false},
		{"CT", Card{Clubs, Ten}, false},
		{"D2", Card{Diamonds, Two}, false},
		{"HK", Card{Hearts, King}, false},
		{"SQ", Card{Spades, Queen}, false},
		{"DJ", Card{Diamonds, Jack}, false},
		// Invalid inputs
		{"", Card{}, true},
		{"H", Card{}, true},
		{"HAA", Card{}, true},
		{"X5", Card{}, true},
		{"HX", Card{}, true},
	}
	for _, tt := range tests {
		got, err := ParseCard(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("ParseCard(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && got != tt.want {
			t.Errorf("ParseCard(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestCardString(t *testing.T) {
	tests := []struct {
		card Card
		want string
	}{
		{Card{Hearts, Ace}, "HA"},
		{Card{Spades, Seven}, "S7"},
		{Card{Clubs, Ten}, "CT"},
		{Card{Diamonds, Two}, "D2"},
	}
	for _, tt := range tests {
		got := tt.card.String()
		if got != tt.want {
			t.Errorf("Card{%v, %v}.String() = %q, want %q", tt.card.Suit, tt.card.Rank, got, tt.want)
		}
	}
}

func TestParseCardRoundTrip(t *testing.T) {
	deck := NewDeck()
	for _, c := range deck {
		s := c.String()
		parsed, err := ParseCard(s)
		if err != nil {
			t.Errorf("ParseCard(%q) error = %v", s, err)
			continue
		}
		if parsed != c {
			t.Errorf("Round-trip failed: %v -> %q -> %v", c, s, parsed)
		}
	}
}

func TestNewDeck(t *testing.T) {
	deck := NewDeck()
	if len(deck) != 52 {
		t.Errorf("NewDeck() has %d cards, want 52", len(deck))
	}
	if HasDuplicates(deck) {
		t.Error("NewDeck() contains duplicates")
	}
}

func TestHasDuplicates(t *testing.T) {
	c1, _ := ParseCard("HA")
	c2, _ := ParseCard("S7")
	if HasDuplicates([]Card{c1, c2}) {
		t.Error("HasDuplicates should be false for unique cards")
	}
	if !HasDuplicates([]Card{c1, c1}) {
		t.Error("HasDuplicates should be true for duplicate cards")
	}
}

func TestParseCards(t *testing.T) {
	cards, err := ParseCards([]string{"HA", "S7", "CT"})
	if err != nil {
		t.Fatalf("ParseCards error: %v", err)
	}
	if len(cards) != 3 {
		t.Fatalf("ParseCards returned %d cards, want 3", len(cards))
	}

	_, err = ParseCards([]string{"HA", "XX"})
	if err == nil {
		t.Error("ParseCards should return error for invalid card")
	}
}
