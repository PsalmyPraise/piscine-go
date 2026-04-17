package piscine

func LastRune(s string) rune {
	last := rune(0)
	for _, r := range s {
		last = r
	}
	return last
}
