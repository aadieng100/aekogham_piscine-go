package piscine

func AtoiBase(s string, base string) int {
	r := 0
	le := 0
	a := map[rune]bool{}
	for _, c := range base {
		if a[c] || c == '-' || c == '+' {
			return r
		}
		a[c] = true
		le++
	}
	if le > 1 {
		for _, v := range s {
			count := 0
			if a[v] {
				for _, j := range base {
					if j == v {
						break
					}
					count++
				}
				r = r*le + count
			}
		}
	}
	return r
}
