package piscine

import "github.com/01-edu/z01"

func ForEach(f func(int), a []int) {
	for _, v := range a {
		f(v)
	}
	z01.PrintRune('\n')
}
