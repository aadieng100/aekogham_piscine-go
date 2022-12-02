package main

import "github.com/01-edu/z01"

func main() {
	letter := 'z'
	for ; letter <= 'z' && letter >= 'a'; letter-- {
		z01.PrintRune(letter)
	}
	z01.PrintRune('\n')
}
