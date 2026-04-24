package main

import (
	"bufio"
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func printReader(r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		printStr(scanner.Text())
	}
}

func main() {
	if len(os.Args) < 2 {
		printReader(os.Stdin)
		return
	}
	for _, filename := range os.Args[1:] {
		file, err := os.Open(filename)
		if err != nil {
			printStr("ERROR: " + err.Error())
			os.Exit(1)
		}
		defer file.Close()
		printReader(file)
	}
}
