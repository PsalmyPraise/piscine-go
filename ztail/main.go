package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	if len(args) < 3 || args[0] != "-c" {
		return
	}

	var offset int
	fmt.Sscanf(args[1], "%d", &offset)

	files := args[2:]
	hasError := false
	printedSomething := false

	for _, fileName := range files {
		file, err := os.Open(fileName)
		if err != nil {
			// Print error without extra leading newlines
			fmt.Printf("%v\n", err)
			hasError = true
			printedSomething = true
			continue
		}

		// If we've already printed an error or another file,
		// we need a newline BEFORE the next header.
		if len(files) > 1 {
			if printedSomething {
				fmt.Printf("\n")
			}
			fmt.Printf("==> %s <==\n", fileName)
		}

		stats, _ := file.Stat()
		size := stats.Size()
		start := size - int64(offset)
		if start < 0 {
			start = 0
		}

		file.Seek(start, 0)
		data := make([]byte, offset)
		n, _ := file.Read(data)
		os.Stdout.Write(data[:n])

		file.Close()
		printedSomething = true
	}

	if hasError {
		os.Exit(1)
	}
}
