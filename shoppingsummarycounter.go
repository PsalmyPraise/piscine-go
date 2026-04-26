package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)

	word := ""

	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			// store current word (even if empty)
			result[word]++
			word = ""
		} else {
			word += string(str[i])
		}
	}

	// add last word after loop
	result[word]++

	return result
}
