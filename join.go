package piscine

func Join(strs []string, sep string) string {
	res := ""
	for i := 0; i < len(strs)-1; i++ {
		res = res + strs[i] + sep
	}
	res = res + strs[len(strs)-1]
	return res
}
