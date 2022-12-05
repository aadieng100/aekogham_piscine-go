package piscine

func FindNextPrime(nb int) int {
	if nb <= 1 {
		return 2
	}
	cptNbPremier := 0
	for i := 1; i <= nb; i++ {
		if nb%i == 0 {
			cptNbPremier++
		}
		if cptNbPremier >= 3 {
			nb++
			cptNbPremier = 0
			i = 0
		}
	}
	return nb
}
