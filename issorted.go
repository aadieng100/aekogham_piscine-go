package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	trie := make([]bool, len(a)-1)
	for i := 0; i < len(a)-1; i++ {
		if f(a[i], a[i+1]) > 0 {
			trie[i] = true
		} else if f(a[i], a[i+1]) == 0 {
			if f(a[0], a[1]) > 0 {
				trie[i] = true
			} else if f(a[i], a[i+1]) < 0 {
				trie[i] = false
			}
		} else {
			trie[i] = false
		}
	}
	nP := 0
	nN := 0
	for _, v := range trie {
		if v == true {
			nP++
		} else {
			nN++
		}
	}
	if nP == len(trie) || nN == len(trie) {
		return true
	}
	return false
}
