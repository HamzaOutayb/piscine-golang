package piscine

func ListReverse(l *List) {
	var prev *NodeL
	current := l.Head
	var next *NodeL

	for current != nil {
		next = current.Next
		current.Next = prev
		prev = current
		current = next
	}

	l.Head, l.Tail = l.Tail, l.Head
}
