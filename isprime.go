package piscine

func IsPrime(nb int) bool {
	cptNbPremier := 0
	for i := 1; i <= nb; i++ {
		if nb%i == 0 {
			cptNbPremier++
		}
	}
	if cptNbPremier == 2 && nb > 1 {
		return true
	}
	return false
}
