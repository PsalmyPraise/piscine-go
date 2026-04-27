package piscine

func LoafOfBread(str string) string {
	// Count non-space characters
	count := 0
	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			count++
		}
	}

	// If no valid characters → just newline
	if count == 0 {
		return "\n"
	}

	// If less than 5 valid characters → invalid
	if count < 5 {
		return "Invalid Output\n"
	}

	result := ""
	word := ""
	letterCount := 0

	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			word += string(str[i])
			letterCount++
		}

		if letterCount == 5 {
			if result != "" {
				result += " "
			}
			result += word

			word = ""
			letterCount = 0

			// Skip next character
			i++
		}
	}

	// Add remaining characters
	if word != "" {
		if result != "" {
			result += " "
		}
		result += word
	}

	return result + "\n"
}
