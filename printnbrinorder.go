package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	var digits [10]int
	var count [10]int

	if n == 0 {
		z01.PrintRune('0')
		return
	}

	for n > 0 {
		digits[n%10]++
		count[n%10]++
		n /= 10
	}

	for i := 0; i <= 9; i++ {
		for count[i] > 0 {
			z01.PrintRune(rune('0' + i))
			count[i]--
		}
	}
	_ = digits
}
