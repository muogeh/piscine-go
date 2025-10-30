package piscine

func ListLast(l *List) interface{} {
	if l.Head == nil { // If the list is empty
		return nil
	}

	it := l.Head
	for it.Next != nil { // Traverse until the last node
		it = it.Next
	}

	return it.Data
}
