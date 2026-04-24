package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]

	// 1. Basic validation: We need -c, a value, and at least one file
	if len(args) < 3 || args[0] != "-c" {
		return
	}

	// 2. Parse the offset value (e.g., "4" from -c 4)
	offsetVal := 0
	fmt.Sscanf(args[1], "%d", &offsetVal)

	files := args[2:]
	exitStatus := 0

	for i, fileName := range files {
		file, err := os.Open(fileName)
		// Handle Error Cases
		if err != nil {
			fmt.Printf("%s\n", err.Error())
			exitStatus = 1
			// If it's not the last file and there are more coming,
			// we might need a newline depending on the specific test runner
			if i < len(files)-1 {
				fmt.Printf("\n")
			}
			continue
		}

		// Header Logic: Only if more than one file is provided
		if len(files) > 1 {
			fmt.Printf("==> %s <==\n", fileName)
		}

		// 3. Jump to the end of the file (The "Tail" part)
		stats, _ := file.Stat()
		fileSize := stats.Size()

		startPos := fileSize - int64(offsetVal)
		if startPos < 0 {
			startPos = 0
		}

		// Seek moves the "read pointer" to our calculated position
		file.Seek(startPos, 0)

		// 4. Read and Print the remaining content
		buffer := make([]byte, offsetVal)
		n, _ := file.Read(buffer)
		fmt.Printf("%s", string(buffer[:n]))

		// 5. Newline between files (but not after the last one)
		if i < len(files)-1 {
			fmt.Printf("\n")
		}

		file.Close()
	}

	if exitStatus != 0 {
		os.Exit(exitStatus)
	}
}
