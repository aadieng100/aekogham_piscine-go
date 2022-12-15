package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args
	for i, v := range args {
		if i != 0 && v == "01" || v == "galaxy" || v == "galaxy 01" {
			fmt.Println("Alert!!!")
			break
		}
	}
}
