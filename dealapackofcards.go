package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	cardsPerPlayer := len(deck) / 4 // 12 / 4 = 3

	for player := 1; player <= 4; player++ {

		// find where this player's cards start
		start := (player - 1) * cardsPerPlayer

		// print the player label
		fmt.Printf("Player %d: ", player)

		// print their 3 cards
		for i := 0; i < cardsPerPlayer; i++ {
			if i > 0 {
				fmt.Printf(", ") // comma before every card except the first
			}
			fmt.Printf("%d", deck[start+i])
		}

		// move to next line
		fmt.Printf("\n")
	}
}
