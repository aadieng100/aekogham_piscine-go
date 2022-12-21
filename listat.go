package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	n := 0
	for l != nil {
		if n == pos {
			return l
		}
		n++
		l = l.Next
	}
	return nil
}
