package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	name := os.Args[0]
	start := 0
	for i, c := range name {
		if c == '/' {
			start = i + 1
		}
	}
	for _, c := range name[start:] {
		z01.PrintRune(c)
	}
	z01.PrintRune('\n')
}
