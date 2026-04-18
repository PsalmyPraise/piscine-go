package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for i := 0; i < len(s); i++ {
		z01.PrintRune(rune(s[i]))
	}
}

func printHelp() {
	printStr("--insert\n")
	printStr("  -i\t This flag inserts the string into the string passed as argument.\n")
	printStr("--order\n")
	printStr("  -o\t This flag will behave like a boolean, if it is called it will order the argument.\n")
}

func main() {
	args := os.Args[1:]
	insertStr := ""
	baseStr := ""
	shouldOrder := false
	showHelp := false

	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			showHelp = true
		} else if len(arg) >= 9 && arg[:9] == "--insert=" {
			insertStr = arg[9:]
		} else if len(arg) >= 3 && arg[:3] == "-i=" {
			insertStr = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			shouldOrder = true
		} else {
			baseStr = arg
		}
	}

	if showHelp {
		printHelp()
		return
	}

	// Combine strings into a byte slice
	combined := []byte(baseStr + insertStr)

	// Sort using bytes
	if shouldOrder {
		res := []byte(combined)
		for i := 0; i < len(res)-1; i++ {
			for j := i + 1; j < len(res); j++ {
				if res[i] > res[j] {
					res[i], res[j] = res[j], res[i]
				}
			}
		}
		// Output byte by byte
		for i := 0; i < len(res); i++ {
			z01.PrintRune(rune(res[i]))
		}
		z01.PrintRune('\n')
		return
	}

	for i := 0; i < len(combined); i++ {
		z01.PrintRune(rune(combined[i]))
	}
	z01.PrintRune('\n')
}
