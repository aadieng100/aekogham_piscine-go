package piscine

func ToUpper(s string) string {
	mLower := "abcdefghijklmnopqrstuvwxyz"
	mUpper := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	mString := ""
	for i := 0; i < len(s); i++ {
		miniscule := false
		for j := 0; j < len(mLower); j++ {
			if s[i] == mLower[j] {
				mString += string(mUpper[j])
				miniscule = true
			}
		}
		if miniscule == false {
			mString += string(s[i])
		}
	}
	return mString
}
