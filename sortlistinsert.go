package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	// Step 1: Create the new node
	newNode := &NodeI{Data: data_ref}

	// Step 2: List is empty or new node belongs at the front
	if l == nil || data_ref <= l.Data {
		newNode.Next = l
		return newNode
	}

	// Step 3: Walk until we find the right gap
	current := l
	for current.Next != nil && current.Next.Data < data_ref {
		current = current.Next
	}

	// Step 4: Insert new node into the gap
	newNode.Next = current.Next
	current.Next = newNode

	// Step 5: Return the head
	return l
}
