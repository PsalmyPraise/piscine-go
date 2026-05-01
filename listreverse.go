package piscine

func ListReverse(l *List) {
	// Step 1: Current Head will become the new Tail
	l.Tail = l.Head

	// Step 2: Set up three pointers
	var prev *NodeL
	current := l.Head

	// Step 3: Walk and flip every arrow
	for current != nil {
		next := current.Next // save the road ahead
		current.Next = prev  // flip this arrow backward
		prev = current       // move prev forward
		current = next       // move current forward
	}

	// Step 4: prev is now sitting on the last node = new Head
	l.Head = prev
}
