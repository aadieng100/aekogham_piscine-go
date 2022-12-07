package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	pg := os.Args
	for i, v := range pg {
		for _, j := range v {
			if i != 0 {
				z01.PrintRune(j)
			}
		}
		z01.PrintRune('\n')
	}
}
