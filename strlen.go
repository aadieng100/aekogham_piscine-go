package piscine

func StrLen(s string) int {
	nbRunes := 0
	for i := 0; i < len(s); i++ {
		nbRunes++
	}
	return nbRunes
}
