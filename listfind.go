package piscine

func CompStr(a, b interface{}) bool {
	return a == b
}

func ListFind(l *List, ref interface{}, comp func(a, b interface{}) bool) *interface{} {
	// Step 1: Start at Head
	current := l.Head

	// Step 2-4: Walk and compare each node
	for current != nil {
		if comp(current.Data, ref) {
			return &current.Data
		}
		current = current.Next
	}

	// Step 4: Nothing matched
	return nil
}
