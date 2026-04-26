package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	players := 4
	cardsPerPlayer := len(deck) / players

	for i := 0; i < players; i++ {
		start := i * cardsPerPlayer
		end := start + cardsPerPlayer
		hand := deck[start:end]

		fmt.Printf("Player %d: ", i+1)
		for j, card := range hand {
			if j < len(hand)-1 {
				fmt.Printf("%d, ", card)
			} else {
				fmt.Printf("%d", card)
			}
		}
		fmt.Println()
	}
}
