package piscine

func ListRemoveIf(l *List, data_ref interface{}) {
	// Step 1: Remove matching nodes at the front
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}

	// Step 2: If list is now empty, clear Tail too
	if l.Head == nil {
		l.Tail = nil
		return
	}

	// Step 3: Walk the rest with two pointers
	prev := l.Head
	current := l.Head.Next

	for current != nil {
		if current.Data == data_ref {
			// Step 4: Match → skip this node
			prev.Next = current.Next
		} else {
			// Step 5: No match → move prev forward
			prev = current
		}
		current = current.Next
	}

	// Step 6: prev is now the last remaining node
	l.Tail = prev
}
