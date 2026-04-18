package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, c := range s {
		z01.PrintRune(c)
	}
}

func printHelp() {
	printStr("--insert\n")
	printStr("  -i\t This flag inserts the string into the string passed as argument.\n")
	printStr("--order\n")
	printStr("  -o\t This flag will behave like a boolean, if it is called it will order the argument.\n")
}

func sortString(s string) string {
	chars := []rune(s)
	for i := 0; i < len(chars); i++ {
		for j := 0; j < len(chars)-1-i; j++ {
			if chars[j] > chars[j+1] {
				chars[j], chars[j+1] = chars[j+1], chars[j]
			}
		}
	}
	return string(chars)
}

func hasPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return s[:len(prefix)] == prefix
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		return
	}

	insert := ""
	order := false
	str := ""

	for _, arg := range args {
		if arg == "--help" || arg == "-h" {
			printHelp()
			return
		} else if hasPrefix(arg, "--insert=") {
			insert = arg[len("--insert="):]
		} else if hasPrefix(arg, "-i=") {
			insert = arg[len("-i="):]
		} else if arg == "--insert" || arg == "-i" {
			printHelp()
			return
		} else if arg == "--order" || arg == "-o" {
			order = true
		} else {
			str = arg
		}
	}

	result := str + insert

	if order {
		result = sortString(result)
	}

	fmt.Println(result)
}
