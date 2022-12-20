package piscine

func ListSize(l *List) int {
	nb := 0
	n := l.Head
	for n != nil {
		nb++
		n = n.Next
	}
	return nb
}
