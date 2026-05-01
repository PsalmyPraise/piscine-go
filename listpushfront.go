package piscine

func ListPushFront(l *List, data interface{}) {
	// Step 1: Create a new node
	newNode := &NodeL{Data: data}

	// Step 2: Check if the list is empty
	if l.Head == nil {
		l.Head = newNode
		l.Tail = newNode
		return
	}

	// Step 3: New node points forward to the current Head
	newNode.Next = l.Head

	// Step 4: Update Head to the new node
	l.Head = newNode
}
