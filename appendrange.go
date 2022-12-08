package piscine

func AppendRange(min, max int) []int {
	var mTab []int
	if min < max {
		for i := min; i < max; i++ {
			mTab = append(mTab, i)
		}
	}
	return mTab
}
