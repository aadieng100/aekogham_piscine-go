package piscine

func IsPrime(nb int) bool {
	if nb > 1 {
		cptNbPremier := 0
		for i := 1; i <= nb; i++ {
			if cptNbPremier >= 3 {
				return false
			} else if nb%i == 0 {
				cptNbPremier++
			}
		}
		if cptNbPremier == 2 {
			return true
		}
	}
	return false
}
