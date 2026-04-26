package piscine

func Compact(ptr *[]string) int {
	result := []string{}

	for _, word := range *ptr {
		if word != "" {
			result = append(result, word)
		}
	}

	*ptr = result

	return len(result)
}
