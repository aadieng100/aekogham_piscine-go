package piscine

func Sqrt(nb int) int {
	res := 1
	for nb != IterativePower(res, 2) {
		res++
		if res > nb {
			return 0
		}
	}
	if nb == IterativePower(res, 2) {
		return res
	}
	return 0
}
