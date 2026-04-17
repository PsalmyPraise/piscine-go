package piscine

func Capitalize(s string) string {
	result := []rune(s)
	newWord := true

	for i, r := range result {
		isAlnum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if isAlnum {
			if newWord {
				if r >= 'a' && r <= 'z' {
					result[i] = r - 32
				}
				newWord = false
			} else {
				if r >= 'A' && r <= 'Z' {
					result[i] = r + 32
				}
			}
		} else {
			newWord = true
		}
	}

	return string(result)
}
