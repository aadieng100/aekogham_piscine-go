package piscine

func MakeRange(min, max int) []int {
	var mTab []int

	if min < max {
		for i := min; i < max; i++ {
			mTab[i] = i
		}
	}
	return mTab
}
