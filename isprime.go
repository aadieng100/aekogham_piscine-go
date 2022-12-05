package piscine

func IsPrime(nb int) bool {
	if nb > 1 && nb <= 2147483647 {
		cptNbPremier := 0
		for i := 1; i <= nb; i++ {
			if nb%i == 0 {
				cptNbPremier++
			}
		}
		if cptNbPremier == 2 {
			return true
		}
	}
	return false
}
