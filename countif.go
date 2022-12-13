package piscine

func CountIf(f func(string) bool, tab []string) int {
	for i, v := range tab {
		if f(v) {
			return i + 1
		}
	}
	return 0
}
