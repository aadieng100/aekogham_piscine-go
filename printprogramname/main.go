package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	pg := os.Args
	/*mStr := ""
	nb := 0
	for i := len(pg[0]) - 1; i >= 0; i-- {
		if rune(pg[0][i]) == '/' {
			nb++
			if nb == 6 {
				break
			}
		} else {
			mStr += string(pg[0][i])
		}
	}*/

	for _, valeur := range pg[0] {
		if valeur != '.' && valeur != '/' {
			z01.PrintRune(valeur)
		}
	}
	z01.PrintRune('\n')
}
