package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	// Validate base
	if len(base) < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}
	for i, c := range base {
		if c == '+' || c == '-' {
			z01.PrintRune('N')
			z01.PrintRune('V')
			return
		}
		for j, d := range base {
			if i != j && c == d {
				z01.PrintRune('N')
				z01.PrintRune('V')
				return
			}
		}
	}

	// Handle negative
	if nbr < 0 {
		z01.PrintRune('-')
		nbr = -nbr
	}

	baseLen := len(base)
	runes := []rune(base)

	if nbr == 0 {
		z01.PrintRune(runes[0])
		return
	}

	digits := []rune{}
	for nbr > 0 {
		digits = append([]rune{runes[nbr%baseLen]}, digits...)
		nbr /= baseLen
	}

	for _, r := range digits {
		z01.PrintRune(r)
	}
}
