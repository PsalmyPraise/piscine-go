package piscine

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	negative := false

	for _, r := range s {
		if r == '-' && !negative {
			negative = true
			sign = -1
		} else if r >= '0' && r <= '9' {
			result = result*10 + int(r-'0')
		}
	}

	return result * sign
}
