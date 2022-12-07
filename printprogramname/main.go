package main

import (
	"os"

	"github.com/01-edu/z01"

	"piscine"
)

func main() {
	pg := os.Args
	s := ""
	for i := len(pg[0]) - 1; i >= 0; i-- {
		if rune(pg[0][i]) == '/' {
			break
		} else {
			s += string(pg[0][i])
		}
	}
	sRev := piscine.StrRev(s)
	for i := 0; i < len(sRev); i++ {
		z01.PrintRune(rune(sRev[i]))
	}
	z01.PrintRune('\n')
}
