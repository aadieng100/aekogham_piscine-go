package piscine

func Index(s string, toFind string) int {
	if len(toFind) == 0 {
		return 0
	}
	for i := 0; i < len(s); i++ {
		if toFind[0] == s[i] && ((toFind[0] >= 48 && toFind[0] <= 57) || (toFind[0] >= 65 && toFind[0] <= 90) || (toFind[0] >= 97 && toFind[0] <= 122)) {
			return i
		}
	}
	return -1
}
