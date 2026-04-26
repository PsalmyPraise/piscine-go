package piscine

func Rot14(s string) string {
	result := ""

	for _, ch := range s {
		if ch >= 'A' && ch <= 'Z' {
			ch = 'A' + (ch-'A'+14)%26
		} else if ch >= 'a' && ch <= 'z' {
			ch = 'a' + (ch-'a'+14)%26
		}
		result += string(ch)
	}

	return result
}
