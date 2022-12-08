package piscine

func SplitWhiteSpaces(s string) []string {
	var tabS []string
	mS := ""
	for i := 0; i < len(s); i++ {
		if i == len(s)-1 && string(s[i]) != " " && string(s[i]) != "\t" && string(s[i]) != "\n" {
			mS += string(s[i])
			tabS = append(tabS, mS)
		} else if string(s[i]) != " " && string(s[i]) != "\t" && string(s[i]) != "\n" {
			mS += string(s[i])
		} else {
			if len(mS) >= 1 {
				tabS = append(tabS, mS)
				mS = ""
			}
		}
	}
	return tabS
}
