package piscine

func IsLower(s string) bool {
	cpt := 0
	runeS := []rune(s)
	for i := 0; i < len(runeS); i++ {
		if runeS[i] >= 97 && runeS[i] <= 122 {
			cpt++
		}
	}
	if cpt == len(runeS) {
		return true
	}
	return false
}
