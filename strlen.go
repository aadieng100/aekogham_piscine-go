package piscine

func StrLen(s string) int {
	nbRunes := 0
	nb := 0
	for i := 0; i < len(s); i++ {
		if s[i] >= 32 && s[i] <= 126 {
			nbRunes++
		} else if s[i] > 126 && s[i] <= 255 {
			nb++
		}
	}
	return nbRunes + (nb / 2)
}
