package piscine

func ListReverse(l *List) {
	cour := l.Head
	var preced *NodeL
	var next *NodeL
	for cour != nil {
		next = cour.Next
		cour.Next = preced
		preced = cour
		cour = next
	}
	l.Head = preced
	l.Tail = next
}
