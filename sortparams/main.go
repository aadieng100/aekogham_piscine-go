package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arg := os.Args
	for i := 1; i < len(arg)-1; i++ {
		for j := i + 1; j < len(arg); j++ {
			if arg[i] > arg[j] {
				arg[i], arg[j] = arg[j], arg[i]
			}
		}
	}
	for i, s := range arg {
		if i != 0 {
			for _, a := range s {
				z01.PrintRune(a)
			}
			z01.PrintRune('\n')
		}
	}
}
