package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := map[string]int{}
	word := ""

	for _, ch := range str {
		if ch == ' ' {
			// only count it if word actually has something
			if word != "" {
				summary[word]++
				word = "" // reset for next word
			}
		} else {
			// build the word character by character
			word += string(ch)
		}
	}

	// catch the very last word (no space after it)
	if word != "" {
		summary[word]++
	}

	return summary
}
