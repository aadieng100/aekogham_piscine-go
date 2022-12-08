package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args[1:]
	l := 0
	for i := range arguments {
		l = i + 1
	}
	if l != 0 {
		str := ""
		first := false
		for _, arg := range arguments {
			if first {
				str += " "
			}
			first = true
			str += arg
		}
		runes := []rune(str)
		var pos []int
		var vw []rune
		for i, r := range runes {
			if r == 'A' || r == 'E' || r == 'I' || r == 'O' || r == 'U' || r == 'a' || r == 'e' || r == 'i' || r == 'o' || r == 'u' {
				pos = append(pos, i)
				vw = append(vw, runes[i])
			}
		}
		swap(vw)
		for i := range pos {
			runes[pos[i]] = vw[i]
		}
		for _, r := range runes {
			z01.PrintRune(r)
		}
	}
	z01.PrintRune('\n')
}

func swap(vw []rune) {
	len := 0
	for i := range vw {
		len = i + 1
	}
	for i, j := 0, len-1; i < j; i, j = i+1, j-1 {
		temp := vw[i]
		vw[i] = vw[j]
		vw[j] = temp
	}
}
