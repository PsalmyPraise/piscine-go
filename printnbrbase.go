package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	runes := []rune(base)
	baseLen := len(runes)

	// Validate base
	if baseLen < 2 {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}
	for i, c := range runes {
		if c == '+' || c == '-' {
			z01.PrintRune('N')
			z01.PrintRune('V')
			return
		}
		for j, d := range runes {
			if i != j && c == d {
				z01.PrintRune('N')
				z01.PrintRune('V')
				return
			}
		}
	}

	// Handle negative
	negative := false
	if nbr < 0 {
		negative = true
	}

	// Build digits using negative remainders to avoid overflow
	digits := []rune{}
	if nbr == 0 {
		digits = append(digits, runes[0])
	}
	for nbr != 0 {
		rem := nbr % baseLen
		if rem < 0 {
			rem = -rem
		}
		digits = append([]rune{runes[rem]}, digits...)
		nbr /= baseLen
	}

	if negative {
		z01.PrintRune('-')
	}
	for _, r := range digits {
		z01.PrintRune(r)
	}
}
