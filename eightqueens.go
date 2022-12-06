package piscine

import "github.com/01-edu/z01"

func DrawRaw(r rune, posR int, runes []rune) {
	tmp := runes[posR]
	for i := 0; i < len(runes); i++ {
		if i == posR {
			z01.PrintRune(r)
		} else {
			if runes[i] == r {
				z01.PrintRune(tmp)	
			} else {
				z01.PrintRune(runes[i])
			}
		}
	}
	z01.PrintRune('\n')
}

func EightQueens() {
	s := "12345678"
	queen := '5'
	runes := []rune(s)
	DrawRaw(queen, 1, runes)
	DrawRaw(queen, 3, runes)
	DrawRaw(queen, 5, runes)
	DrawRaw(queen, 7, runes)
	DrawRaw(queen, 2, runes)
	DrawRaw(queen, 4, runes)
	DrawRaw(queen, 6, runes)
	DrawRaw(queen, 0, runes)
}
