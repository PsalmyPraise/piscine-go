package main

import (
	"os"

	"github.com/01-edu/z01"
)

// Helper to check if a character is a vowel (case-insensitive, excluding 'y')
func isVowel(r rune) bool {
	return r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' ||
		r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U'
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	// 1. Collect all vowels from all arguments in order
	var vowels []rune
	for _, arg := range args {
		for _, r := range arg {
			if isVowel(r) {
				vowels = append(vowels, r)
			}
		}
	}

	// 2. Prepare to re-insert vowels in reverse order
	vowelIdx := len(vowels) - 1

	// 3. Iterate through arguments again to print
	for i, arg := range args {
		for _, r := range arg {
			if isVowel(r) {
				// Print the vowel from the end of our collected list
				z01.PrintRune(vowels[vowelIdx])
				vowelIdx--
			} else {
				z01.PrintRune(r)
			}
		}
		// Print a space between arguments, but not after the last one
		if i < len(args)-1 {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
