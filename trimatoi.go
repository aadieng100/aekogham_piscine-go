package piscine

func myAtoi(s string) int {
	myFacteur := 1
	myStringInt := 0
	verifieSigne := 0
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == 45 {
			verifieSigne++
			for j := i - 1; j >= 0; j-- {
				if IsNumeric(string(s[j])) {
					verifieSigne++
				}
			}
		}
		if IsNumeric(string(s[i])) {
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
	if verifieSigne == 1 {
		return -myStringInt
	}
	return myStringInt
}

func TrimAtoi(s string) int {
	if IsPrintable(s) {
		res := myAtoi(s)
		return res
	}
	return 0
}
