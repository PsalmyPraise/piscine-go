package piscine

func compareStrings(a, b string) bool {
	i := 0
	for i < len(a) && i < len(b) {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
		i++
	}
	return len(a) > len(b)
}

func SortWordArr(a []string) {
	n := len(a)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			if compareStrings(a[j], a[j+1]) {
				a[j], a[j+1] = a[j+1], a[j]
			}
		}
	}
}
