package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	// Step 1: Empty or single node, already sorted
	if l == nil || l.Next == nil {
		return l
	}

	// Step 3: Keep passing until no swaps happen
	for {
		swapped := false
		current := l

		// Step 2: One pass — compare each pair
		for current.Next != nil {
			if current.Data > current.Next.Data {
				// Swap the data values, not the nodes
				current.Data, current.Next.Data = current.Next.Data, current.Data
				swapped = true
			}
			current = current.Next
		}

		// Step 3: No swaps happened = fully sorted
		if !swapped {
			break
		}
	}

	// Step 4: Return the head
	return l
}
