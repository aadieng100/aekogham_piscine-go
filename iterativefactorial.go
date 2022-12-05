package piscine

func IterativeFactorial(nb int) int {
	resultat := 1
	if nb == 0 {
		return 1
	}
	if nb > 0 && nb <= 65535 {
		for i := 1; i <= nb; i++ {
			resultat *= i
		}
		return resultat
	}
	return 0
}
