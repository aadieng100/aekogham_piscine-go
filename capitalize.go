package piscine

func Capitalize(s string) string {
	mUpper := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	mLower := "abcdefghijklmnopqrstuvwxyz"
	mString := ""
	mString += string(s[0])
	for i := 1; i < len(s); i++ {
		if IsLower(string(s[i])) && !IsAlpha(string(s[i-1])) {
			for j := 0; j < len(mLower); j++ {
				if s[i] == mLower[j] {
					mString += string(mUpper[j])
				}
			}
		} else {
			mString += string(s[i])
		}
	}
	return mString
}
