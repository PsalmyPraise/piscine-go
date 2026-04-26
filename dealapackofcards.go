package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	for player := 1; player <= 4; player++ {

		// each player gets 3 cards, find where their chunk starts
		start := (player - 1) * 3

		// print player label
		fmt.Printf("Player %d: ", player)

		// print their 3 cards
		for i := 0; i < 3; i++ {
			if i > 0 {
				fmt.Printf(", ")
			}
			fmt.Printf("%d", deck[start+i])
		}

		// next line
		fmt.Printf("\n")
	}
}
