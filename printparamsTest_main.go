package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	pg := os.Args
	for i := 0; i < len(pg); i++ {
		for j := 0; j < len(pg[i]); j++ {
			if rune(pg[i][j]) != '.' && rune(pg[i][j]) != '/' {
				z01.PrintRune(rune(pg[i][j]))
			}
		}
		z01.PrintRune('\n')
	}
}
