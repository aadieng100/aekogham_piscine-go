package piscine

func MakeRange(min, max int) []int {
	var mTab []int

	if min < max {
		j := 0
		for i := min; i < max; i++ {
			mTab[j] = i
			j++
		}
	}
	return mTab
}
