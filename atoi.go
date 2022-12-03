package piscine

func Atoi(s string) int {
	myFacteur := 1
	myStringInt := 0
	nbSigne := 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] != 43 && s[i] != 45 && s[i] != 48 && s[i] != 49 && s[i] != 50 && s[i] != 51 && s[i] != 52 &&
			s[i] != 53 && s[i] != 54 && s[i] != 55 && s[i] != 56 && s[i] != 57 {
			return 0
		} else {
			if !(s[len(s)-1] >= 48 && s[len(s)-1] <= 57) {
				return 0
			} else {
				if s[i] == 45 || s[i] == 43 {
					nbSigne++
				}
				if nbSigne > 1 {
					return 0
				}
				if s[0] == 45 && nbSigne == 1 {
					myStringInt *= -1
				}
				if s[i] == '1' {
					myStringInt += myFacteur * 1
				}
				if s[i] == '2' {
					myStringInt += myFacteur * 2
				}
				if s[i] == '3' {
					myStringInt += myFacteur * 3
				}
				if s[i] == '4' {
					myStringInt += myFacteur * 4
				}
				if s[i] == '5' {
					myStringInt += myFacteur * 5
				}
				if s[i] == '6' {
					myStringInt += myFacteur * 6
				}
				if s[i] == '7' {
					myStringInt += myFacteur * 7
				}
				if s[i] == '8' {
					myStringInt += myFacteur * 8
				}
				if s[i] == '9' {
					myStringInt += myFacteur * 9
				}
				myFacteur *= 10
			}
		}
	}
	return myStringInt
}
