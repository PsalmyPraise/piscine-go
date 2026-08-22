package piscine

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	hasDigit := false

	for _, r := range s {
		if r == '-' && !hasDigit {
			sign = -1
		} else if r >= '0' && r <= '9' {
			hasDigit = true
			result = result*10 + int(r-'0')
		}
	}

	return result * sign
}
