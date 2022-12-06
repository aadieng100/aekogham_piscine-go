package piscine

func Index(s string, toFind string) int {
	runeS := []rune(s)
	runeT := []rune(toFind)
	for i := 0; i < len(runeS)-len(runeT); i++ {
		if toFind == s[i:i+len(runeT)] {
			return i
		}
	}
	return -1
}
