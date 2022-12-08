package piscine

func AppendRange(min, max int) []int {
	var mTab []int
	for i := min; i < max; i++ {
		if min >= max {
			mTab = append(mTab, i)
		}
	}
	return mTab
}
