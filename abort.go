package piscine

func Abort(a, b, c, d, e int) int {
	tab := [5]int{a, b, c, d, e}

	SortIntegerTable(tab[:])

	return tab[2]
}
