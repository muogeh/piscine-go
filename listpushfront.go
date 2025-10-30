package piscine

func ListPushFront(l *List, data interface{}) {
	newNode := &NodeL{Data: data}

	if l.Head == nil { // If the list is empty
		l.Head = newNode
		l.Tail = newNode
	} else { // Insert at the beginning
		newNode.Next = l.Head
		l.Head = newNode
	}
}
