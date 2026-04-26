package piscine

func Unmatch(a []int) int {
	// Step 1: make a tally sheet (map of number -> how many times seen)
	counts := make(map[int]int)

	// Step 2: go through every number and count it
	for _, num := range a {
		counts[num]++
	}

	// Step 3: find the number with an odd count
	for num, count := range counts {
		if count%2 != 0 {
			return num
		}
	}

	// Step 4: everything was paired
	return -1
}
