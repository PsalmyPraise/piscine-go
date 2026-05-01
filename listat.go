package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	// Step 1: Negative position is invalid
	if pos < 0 {
		return nil
	}

	// Step 2: Start at the given node
	current := l

	// Step 3 & 4: Walk forward pos times
	for i := 0; i < pos; i++ {
		if current == nil {
			return nil
		}
		current = current.Next
	}

	// Step 5: Return the node at this position
	return current
}
