package piscine

import "github.com/01-edu/z01"

func PrintComb2() {
	a := 0
	for a <= 98 {
		b := a + 1
		for b <= 99 {
			z01.PrintRune(rune('0' + a/10))
			z01.PrintRune(rune('0' + a%10))
			z01.PrintRune(' ')
			z01.PrintRune(rune('0' + b/10))
			z01.PrintRune(rune('0' + b%10))
			if a != 98 || b != 99 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			b++
		}
		a++
	}
	z01.PrintRune('\n')
}
