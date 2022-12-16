package piscine

func Max(a []int) int {
	nbMax := 0
	for i := 0;i < len(a); i++ {
		if i == 0 {
			nbMax = a[i]
		} else {
            if nbMax > a[i] {
                nbMax = a[i]
            }
        }
	}
	return nbMax
}
