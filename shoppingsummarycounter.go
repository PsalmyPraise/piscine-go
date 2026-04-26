package piscine

import "strings"

func ShoppingSummaryCounter(str string) map[string]int {
	count := make(map[string]int)

	words := strings.Fields(str)

	for _, word := range words {
		count[word]++
	}
	return count
}
