package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	// Convert from baseFrom to decimal
	decimal := 0
	fromLen := len(baseFrom)
	for _, ch := range nbr {
		decimal *= fromLen
		for i, b := range baseFrom {
			if ch == b {
				decimal += i
				break
			}
		}
	}

	// Convert from decimal to baseTo
	toLen := len(baseTo)
	if decimal == 0 {
		return string(baseTo[0])
	}
	result := ""
	for decimal > 0 {
		result = string(baseTo[decimal%toLen]) + result
		decimal /= toLen
	}
	return result
}
