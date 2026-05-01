package piscine

func ListSize(l *List) int {
	// Step 1: Start counter at 0
	count := 0

	// Step 2: Start at Head
	current := l.Head

	// Step 3: Walk through each node
	for current != nil {
		// Step 4: Add 1 for each node visited
		count++
		current = current.Next
	}

	// Step 5: Return the counter
	return count
}
