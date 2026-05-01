package piscine

func ListMerge(l1 *List, l2 *List) {
	// Step 1: If l2 is empty, nothing to do
	if l2.Head == nil {
		return
	}

	// Step 2: If l1 is empty, l1 becomes l2
	if l1.Head == nil {
		l1.Head = l2.Head
		l1.Tail = l2.Tail
		return
	}

	// Step 3: Connect l1's last node to l2's first node
	l1.Tail.Next = l2.Head

	// Step 4: Update l1's Tail to l2's Tail
	l1.Tail = l2.Tail
}
