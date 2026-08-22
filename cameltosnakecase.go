package piscine

func CamelToSnakeCase(s string) string {
	if s == "" {
		return s
	}
	for i := 0; i < len(s); i++ {
		if (s[i] >= '0' && s[i] <= '9') || s[i] == '_' {
			return s
		}
		if s[i] >= 'A' && s[i] <= 'Z' {
			if i == len(s)-1 {
				return s
			}
			if i+1 < len(s) && s[i+1] >= 'A' && s[i] <= 'Z' {
				return s
			}
		}
	}

	result := ""
	for i, char := range s {
		if char >= 'A' && char <= 'Z' && i != 0 {
			result = result + "_" + string(char)
		} else {
			result = result + string(char)
		}
	}
	return result
}
