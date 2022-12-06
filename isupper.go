package piscine

func IsUpper(s string) bool {
	cpt := 0
	runeS := []rune(s)
	for i := 0; i < len(runeS); i++ {
		if runeS[i] >= 65 && runeS[i] <= 90 {
			cpt++
		}
	}
	if cpt == len(runeS) {
		return true
	}
	return false
}
