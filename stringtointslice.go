package piscine

func StringToIntSlice(str string) []int {
	// Step 1: empty int slice to collect results
	result := []int{}

	// Step 2: go through every character
	for _, ch := range str {
		// Step 3: convert the rune to int and add to slice
		result = append(result, int(ch))
	}

	// Step 4: return the finished slice
	return result
}
