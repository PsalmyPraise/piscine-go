package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// 1. Check for Help or No Arguments
	if len(args) == 0 || containsHelp(args) {
		printHelp()
		return
	}

	var strToProcess string
	var insertStr string
	orderFlag := false

	// 2. Parse Arguments
	for _, arg := range args {
		if hasPrefix(arg, "--insert=") {
			insertStr = arg[9:]
		} else if hasPrefix(arg, "-i=") {
			insertStr = arg[3:]
		} else if arg == "--order" || arg == "-o" {
			orderFlag = true
		} else {
			// If it's not a flag, it's the main string to process
			strToProcess = arg
		}
	}

	// 3. Process Logic
	result := strToProcess + insertStr

	if orderFlag {
		result = sortASCII(result)
	}

	// 4. Output
	fmt.Println(result)
}

// Helper: Manual prefix check
func hasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[0:len(prefix)] == prefix
}

// Helper: Check for help flags
func containsHelp(args []string) bool {
	for _, a := range args {
		if a == "--help" || a == "-h" {
			return true
		}
	}
	return false
}

// Helper: Sort string by ASCII
func sortASCII(s string) string {
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		for j := i + 1; j < len(r); j++ {
			if r[i] > r[j] {
				r[i], r[j] = r[j], r[i]
			}
		}
	}
	return string(r)
}

// Helper: Print formatted help message
func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}
