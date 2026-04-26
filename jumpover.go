package piscine

func JumpOver(str string) string {
	// empty string → just newline
	if str == "" {
		return "\n"
	}

	result := ""

	for i, ch := range str {
		// every third character: index 2, 5, 8...
		if (i+1)%3 == 0 {
			result += string(ch)
		}
	}

	// no third characters found → just newline
	if result == "" {
		return "\n"
	}

	return result + "\n"
}
