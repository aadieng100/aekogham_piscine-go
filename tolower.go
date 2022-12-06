package piscine

func ToLower(s string) string {
	mLower := "abcdefghijklmnopqrstuvwxyz"
	mUpper := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	mString := ""
	for i := 0; i < len(s); i++ {
		majuscule := false
		for j := 0; j < len(mUpper); j++ {
			if s[i] == mUpper[j] {
				mString += string(mLower[j])
				majuscule = true
			}
		}
		if majuscule == false {
			mString += string(s[i])
		}
	}
	return mString
}
