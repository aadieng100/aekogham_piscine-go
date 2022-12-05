package piscine

func FindNextPrime(nb int) int {
	cptNbPremier := 0
	i := 1
	for i <= nb {
		if cptNbPremier >= 3 {
			nb++
			cptNbPremier = 0
			i = 0
		} else if nb%i == 0 {
			cptNbPremier++
		}
		i++
	}
	if cptNbPremier == 2 {
		return nb
	}
	return FindNextPrime(nb + 1)
}
