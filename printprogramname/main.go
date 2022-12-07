package main

import (
	"os"

	"github.com/01-edu/z01"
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

	for i := len(s) - 1; i >= 0; i-- {
		z01.PrintRune(rune(s[i]))
	}
	z01.PrintRune('\n')
}
