package piscine

func StrRev(s string) string {
	sRev := []rune(s)
	j := 0
	for i := len(s) - 1; i >= 0; i-- {
		sRev[j] = rune(s[i])
		j++
	}
	return string(sRev)
}
