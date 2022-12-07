package main

import (
	"os"

	"github.com/01-edu/z01"
)

func myUpper(s string) string {
	mLower := "abcdefghijklmnopqrstuvwxyz"
	mUpper := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	mString := ""
	for i := 0; i < len(s); i++ {
		miniscule := false
		for j := 0; j < len(mLower); j++ {
			if s[i] == mLower[j] {
				mString += string(mUpper[j])
				miniscule = true
			}
		}
		if miniscule == false {
			mString += string(s[i])
		}
	}
	return mString
}

func myNumeric(s string) bool {
	for i := 0; i < len(s); i++ {
		if !(s[i] >= 48 && s[i] <= 57) {
			return false
		}
	}
	return true
}

func PrintARune(s string) rune{
	if s == "1" {
		return 'a'
	} else if s == "2" {
		return 'a'
	} else if s == "3" {
		return 'a'
	} else if s == "4" {
		return 'a'
	} else if s == "5" {
		return 'a'
	} else if s == "6" {
		return 'a'
	} else if s == "7" {
		return 'a'
	} else if s == "8" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "1" {
		return 'a'
	} else if s == "26" {
		return 'z'
	}
	return ' '
}

func main() {
	arg := os.Args
	// mL := "abcdefghijklmnopqrstuvwxyz"
	// mU := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for i := 1; i < len(arg); i++ {
		if myNumeric(arg[i]) && arg[i] >= "1" && arg[i] <= "26" {
		} else {
			z01.PrintRune(' ')
		}
		if arg[i] == "--upper" {
			z01.PrintRune('\n')
		} else {
			for j := 0; j < len(arg[i]); j++ {
			}
		}
	}
}
