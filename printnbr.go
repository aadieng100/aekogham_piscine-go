package piscine

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	convertIntInString := string(n)
	for i := 0; i < len(convertIntInString); i++ {
		z01.PrintRune(rune(convertIntInString[i]))
	}
}
