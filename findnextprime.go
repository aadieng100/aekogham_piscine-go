package piscine

func FindNextPrime(nb int) int {
	if nb > 0 {
		cptNbPremier := 0
		for i := 1; i <= nb; i++ {
			if cptNbPremier >= 3 {
				return FindNextPrime(nb + 1)
			} else if nb%i == 0 {
				cptNbPremier++
			}
		}
		if cptNbPremier == 2 {
			return nb
		}
	}
	return FindNextPrime(nb + 1)
}
