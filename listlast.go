package piscine

func ListLast(l *List) interface{} {
	if l.Head == nil {
		return nil
	}
	b := l.Head
	for b.Next != nil {
		b = b.Next
	}
	return b.Data
}
