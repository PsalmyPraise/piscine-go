package piscine

func AtoiBase(s string, base string) int {
	runes := []rune(base)
	baseLen := len(runes)

	// Validate base
	if baseLen < 2 {
		return 0
	}
	for i, c := range runes {
		if c == '+' || c == '-' {
			return 0
		}
		for j, d := range runes {
			if i != j && c == d {
				return 0
			}
		}
	}

	// Build index map
	indexMap := make(map[rune]int)
	for i, c := range runes {
		indexMap[c] = i
	}

	// Convert
	result := 0
	for _, c := range s {
		result = result*baseLen + indexMap[c]
	}

	return result
}
