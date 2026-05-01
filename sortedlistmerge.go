package piscine

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	// Step 1: If either list is empty, return the other
	if n1 == nil {
		return n2
	}
	if n2 == nil {
		return n1
	}

	// Step 2: Pick the smaller head as the starting point
	var head *NodeI
	if n1.Data <= n2.Data {
		head = n1
		n1 = n1.Next
	} else {
		head = n2
		n2 = n2.Next
	}

	// Step 3: Walk both lists, always picking the smaller node
	current := head
	for n1 != nil && n2 != nil {
		if n1.Data <= n2.Data {
			current.Next = n1
			n1 = n1.Next
		} else {
			current.Next = n2
			n2 = n2.Next
		}
		current = current.Next
	}

	// Step 4: Attach whatever list still has nodes
	if n1 != nil {
		current.Next = n1
	} else {
		current.Next = n2
	}

	// Step 5: Return the head
	return head
}
