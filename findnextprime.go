package piscine

func FindNextPrime(nb int) int {
	if nb > 0 {
		cptNbPremier := 0
		i := 1
		for i <= nb {
			if nb%i == 0 {
				cptNbPremier++
			}
			if cptNbPremier >= 3 {
				nb++
				cptNbPremier = 0
				i = 0
			}
			i++
		}
		return nb
	} else if nb == 1 {
		return 1
	}
	return 2
}
