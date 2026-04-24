package main

import (
	"fmt"
	"os"
)

func atoi(s string) int {
	n := 0
	for _, r := range s {
		n = n*10 + int(r-'0')
	}
	return n
}

func main() {
	args := os.Args[1:]
	n := atoi(args[1])
	files := args[2:]
	multiple := len(files) > 1
	exitCode := 0
	first := true

	for _, filename := range files {
		file, err := os.Open(filename)
		if err != nil {
			fmt.Printf("%v\n", err)
			exitCode = 1
			continue
		}

		info, err := file.Stat()
		if err != nil {
			fmt.Printf("%v\n", err)
			exitCode = 1
			file.Close()
			continue
		}

		if multiple {
			if !first {
				fmt.Printf("\n")
			}
			fmt.Printf("==> %s <==\n", filename)
			first = false
		}

		size := info.Size()
		offset := size - int64(n)
		if offset < 0 {
			offset = 0
		}

		buf := make([]byte, size-offset)
		file.ReadAt(buf, offset)
		fmt.Printf("%s", buf)
		file.Close()
	}

	os.Exit(exitCode)
}
