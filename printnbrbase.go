package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	l := StrLength(base)
	ru := []rune(base)
	va := true
	if l < 2 {
		va = false
	} else {
		for i := 0; i < l; i++ {
			if ru[i] == '-' || ru[i] == '+' {
				va = false
			}
			for j := i + 1; j < l; j++ {
				if ru[i] == ru[j] {
					va = false
				}
			}
		}
	}
	if !va {
		z01.PrintRune('N')
		z01.PrintRune('V')
	} else {
		if nbr == 0 {
			z01.PrintRune(ru[0])
		} else {
			if nbr < 0 {
				z01.PrintRune('-')
			}
			BaseRecursion(nbr, ru, l)
		}
	}
}

func BaseRecursion(n int, runes []rune, len int) {
	if n/len != 0 {
		BaseRecursion(n/len, runes, len)
	}
	mod := n % len
	if mod < 0 {
		mod = -mod
	}
	z01.PrintRune(runes[mod])
}

func StrLength(str string) int {
	runes := []rune(str)
	var count int = 0
	for i := range runes {
		count++
		i++
	}
	return count
}
