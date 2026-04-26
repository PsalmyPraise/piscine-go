package piscine

func Unmatch(a []int) int {
	// Step 1: count everything (map is fine for counting)
	counts := make(map[int]int)
	for _, num := range a {
		counts[num]++
	}

	// Step 2: go through the ORIGINAL SLICE (not the map) to find odd count
	// This preserves order — first unpaired number wins
	seen := make(map[int]bool)
	for _, num := range a {
		if seen[num] {
			continue // already checked this number
		}
		seen[num] = true
		if counts[num]%2 != 0 {
			return num
		}
	}

	return -1
}
