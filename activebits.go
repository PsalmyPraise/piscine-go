package piscine

func ActiveBits(n int) int {
	count := 0

	// keep going until no more 1s left
	for n > 0 {

		// check if the rightmost bit is 1
		if n&1 == 1 {
			count++
		}

		// shift right — move to the next bit
		n = n >> 1
	}

	return count
}
