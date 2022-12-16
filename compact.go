package piscine

func Compact(ptr *[]string) int {
	count := 0
	for _, v := range *ptr {
		if v != "" {
			count++
		}
	}
	tab := make([]string, count)
	i := 0
	for _, v := range *ptr {
		if v != "" {
			tab[i] = v
			i++
		}
	}
	*ptr = tab
	return count
}
