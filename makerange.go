package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	mTab := make([]int, max-min)
	for i := 0; i < max-min; i++ {
		mTab[i] = i + min
	}
	return mTab
}
