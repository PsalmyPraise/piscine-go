package piscine

func Abort(a, b, c, d, e int) int {
	praise := []int{a, b, c, d, e}

	for a := 0; a < 5; a++ {
		for b := 0; b < 4; b++ {
			if praise[b] > praise[b+1] {
				praise[b], praise[b+1] = praise[b+1], praise[b]
			}
		}
	}

	return praise[2]
}
