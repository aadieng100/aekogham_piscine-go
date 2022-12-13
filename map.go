package piscine

func Map(f func(int) bool, a []int) []bool {
	val := make([]bool, len(a))
	for i, v := range a {
		if f(v) {
			val[i] = true
		} else {
			val[i] = false
		}
	}
	return val
}
