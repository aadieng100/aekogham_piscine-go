package piscine

func Index(s string, toFind string) int {
	if len(toFind) == 0 {
		return 0
	}
	if s >= toFind || s <= toFind {
		for i := 0; i < len(s); i++ {
			if toFind[0] == s[i] {
				return i
			}
		}
	}
	return -1
}
