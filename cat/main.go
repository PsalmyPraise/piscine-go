package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func printReader(r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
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
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		printReader(file)
	}
}
