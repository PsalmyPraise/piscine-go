package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n < 0 {
		z01.PrintRune('-')

		if n == -9223372036854775808 { // Min Int ca
			PrintNbr(922337203685477580)

			z01.PrintRune('8')
			return
		}
		n = -n
	}

	recursivePrint(n)
}

func recursivePrint(n int) {
	if n == 0 {
		return
	}

	recursivePrint(n / 10)

	digit := n % 10
	z01.PrintRune('0' + rune(digit))
}
