package piscine

func Index(s string, toFind string) int {
	sRunes := []rune(s)
	findRunes := []rune(toFind)
	sLen := len(sRunes)
	fLen := len(findRunes)

	if fLen == 0 {
		return 0
	}

	for i := 0; i <= sLen-fLen; i++ {
		match := true
		for j := 0; j < fLen; j++ {
			if sRunes[i+j] != findRunes[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
