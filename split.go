package piscine

func Split(s, sep string) []string {
	tailleS := len(s)
	tailleSep := len(sep)
	for i := 0; i < tailleS-tailleSep; i++ {
		if s[i:i+tailleSep] == sep {
			s = s[:i] + " " + s[i+tailleSep:]
			tailleS -= tailleSep
		}
	}
	return SplitWhiteSpaces(s)
}
