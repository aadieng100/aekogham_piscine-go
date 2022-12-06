package piscine

func Index(s string, toFind string) int {
	if len(toFind) == 0 || toFind[0] == 32 {
		return 0
	}
	if (toFind[0] > 90 && toFind[0] < 97) || toFind[0] < 65 || toFind[0] > 122 {
		// (toFind[0] < 65 && toFind[0] > 90) && (toFind[0] < 97 && toFind[0] > 122)
		return -1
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
