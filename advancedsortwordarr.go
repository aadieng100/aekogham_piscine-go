package piscine

func AdvancedSortWordArr(a []string, f func(a, b string) int) {
	long := 0
	for str := range a {
		long = str + 1
	}
	t := ""
	for i := 0; i < long-1; i++ {
		for j := i + 1; j < long; j++ {
			if f(a[i], a[j]) > 0 {
				t = a[i]
				a[i] = a[j]
				a[j] = t
			}
		}
	}
}
