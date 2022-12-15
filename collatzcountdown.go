package piscine

func CollatzCountdown(start int) int {
	res := start
	cpt := 0
	if start <= 0 {
		return -1
	}
	for res != 1 {
		if res%2 == 0 {
			cpt++
			res /= 2
		} else {
			cpt++
			res = 3*res + 1
		}
	}
	return cpt
}
