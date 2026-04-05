package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

const (
	SmallJoker = 16
	BigJoker   = 17
)

type Card int

func (c Card) String() string {
	if c == SmallJoker {
		return "🃏小"
	}
	if c == BigJoker {
		return "🃏大"
	}
	if c >= 3 && c <= 9 {
		return fmt.Sprintf("%d", c)
	}
	switch c {
	case 10:
		return "10"
	case 11:
		return "J"
	case 12:
		return "Q"
	case 13:
		return "K"
	case 14:
		return "A"
	case 15:
		return "2"
	}
	return "?"
}

func NewDeck() []Card {
	deck := make([]Card, 0, 54)
	for i := 0; i < 4; i++ {
		for v := 3; v <= 15; v++ {
			deck = append(deck, Card(v))
		}
	}
	deck = append(deck, SmallJoker, BigJoker)
	return deck
}

func ShuffleDeck(deck []Card) {
	rand.Shuffle(len(deck), func(i, j int) {
		deck[i], deck[j] = deck[j], deck[i]
	})
}

func SortCards(cards []Card) {
	sort.Slice(cards, func(i, j int) bool {
		return cards[i] < cards[j]
	})
}

func cardToStrings(cards []Card) []string {
	result := make([]string, len(cards))
	for i, c := range cards {
		result[i] = c.String()
	}
	return result
}

func parseCardStrings(strs []string) []Card {
	cards := make([]Card, 0, len(strs))
	for _, s := range strs {
		s = strings.TrimSpace(s)
		switch s {
		case "3", "4", "5", "6", "7", "8", "9":
			cards = append(cards, Card(s[0]-'0'))
		case "10":
			cards = append(cards, 10)
		case "J":
			cards = append(cards, 11)
		case "Q":
			cards = append(cards, 12)
		case "K":
			cards = append(cards, 13)
		case "A":
			cards = append(cards, 14)
		case "2":
			cards = append(cards, 15)
		case "🃏小":
			cards = append(cards, SmallJoker)
		case "🃏大":
			cards = append(cards, BigJoker)
		}
	}
	return cards
}
