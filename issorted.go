package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	limit := len(a)
	if limit <= 1 {
		return true
	}

	ascending := true
	descending := true

	for i := 0; i < limit-1; i++ {
		// If f(a, b) > 0, then a > b (Breaking ascending order)
		if f(a[i], a[i+1]) > 0 {
			ascending = false
		}
		// If f(a, b) < 0, then a < b (Breaking descending order)
		if f(a[i], a[i+1]) < 0 {
			descending = false
		}
	}

	return ascending || descending
}
