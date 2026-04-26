package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	summary := map[string]int{}
	word := "" // ✅ fixed name

	for _, ch := range str {
		if ch == ' ' { // ✅ fixed empty rune
			if word != "" {
				summary[word]++
				word = ""
			}
		} else {
			word += string(ch)
		}
	}

	// catch the last word (no space after it)
	if word != "" {
		summary[word]++
	}

	return summary
}
