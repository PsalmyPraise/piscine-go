package piscine

func IsPositiveNode(node *NodeL) bool {
	switch node.Data.(type) {
	case int, float32, float64, byte:
		return node.Data.(int) > 0
	default:
		return false
	}
}

func IsAlNode(node *NodeL) bool {
	switch node.Data.(type) {
	case int, float32, float64, byte:
		return false
	default:
		return true
	}
}

func ListForEachIf(l *List, f func(*NodeL), cond func(*NodeL) bool) {
	// Step 1: Start at Head
	current := l.Head

	// Step 2-5: Walk, check condition, apply f if true
	for current != nil {
		if cond(current) {
			f(current)
		}
		current = current.Next
	}
}
