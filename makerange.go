package piscine

func MakeRange(min, max int) []int {
	if min < max {
		taille := 0
		if min < 0 && max > 0 {
			taille = max - (-min) + 1
		} else if min > 0 && max < 0 {
			taille = -max - min + 1
		} else if min < 0 && max < 0 {
			taille = (-max) - (-min) + 1
		} else {
			taille = max - min + 1
		}
		mTab := make([]int, taille)
		j := 0
		for i := min; i < max; i++ {
			mTab[j] = i
			j++
		}
		return mTab
	}
	var t []int
	return t
}
