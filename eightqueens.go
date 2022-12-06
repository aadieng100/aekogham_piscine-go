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
	queen := '4'
	DrawRaw(queen, 7, []rune("15234786"))
	DrawRaw(queen, 5, []rune("16234578"))
	DrawRaw(queen, 3, []rune("17234568"))
	DrawRaw(queen, 1, []rune("21435678"))
	DrawRaw(queen, 6, []rune("25134678"))
	DrawRaw(queen, 4, []rune("26134578"))
	DrawRaw(queen, 2, []rune("27134568"))
	DrawRaw(queen, 0, []rune("14235678"))
}
