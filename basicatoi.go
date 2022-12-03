package piscine

import "fmt"

func BasicAtoi(s string) int {
	a := 0
	fmt.Sscan(s, &a)
	return a
}
