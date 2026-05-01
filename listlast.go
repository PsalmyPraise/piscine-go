package piscine

func ListLast(l *List) interface{} {
	// Step 1: Check if list is empty
	if l.Tail == nil {
		return nil
	}

	// Step 2 & 3: Go to Tail and return its Data
	return l.Tail.Data
}
