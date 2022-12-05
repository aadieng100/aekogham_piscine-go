package piscine

func IsPrime(nb int) bool {
	if nb > 1 && nb <= 1000000087 {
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
