package piscine

func Capitalize(s string) string {
	mUpper := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	mLower := "abcdefghijklmnopqrstuvwxyz"
	mString := ""
	if IsLower(string(s[0])) {
		for j := 0; j < len(mLower); j++ {
			if s[0] == mLower[j] {
				mString += string(mUpper[j])
			}
		}
	} else {
		mString += string(s[0])
	}

	for i := 1; i < len(s); i++ {
		if IsLower(string(s[i])) && !IsAlpha(string(s[i-1])) {
			for j := 0; j < len(mLower); j++ {
				if s[i] == mLower[j] {
					mString += string(mUpper[j])
				}
			}
		} else {
			if IsUpper(string(s[i])) && IsAlpha(string(s[i-1])) {
				for j := 0; j < len(mUpper); j++ {
					if s[i] == mUpper[j] {
						mString += string(mLower[j])
					}
				}
			} else {
				mString += string(s[i])
			}
		}
	}
	return mString
}
