package main

import "os"

func numeric(s string) bool {
	for i := 0; i < len(s); i++ {
		if !(s[i] == 45 || s[i] >= 48 && s[i] <= 57) {
			return false
		}
	}
	return true
}

func goodOperator(s string) bool {
	if s[0] == '+' || s == "-" || s == "*" || s == "/" || s == "%" {
		return true
	}
	return false
}

func nbr(s string) int {
	switch s {
	case "0":
		return 0
	case "1":
		return 1
	case "2":
		return 2
	case "3":
		return 3
	case "4":
		return 4
	case "5":
		return 5
	case "6":
		return 6
	case "7":
		return 7
	case "8":
		return 8
	case "9":
		return 9
	case "-1":
		return -1
	case "-2":
		return -2
	case "-3":
		return -3
	case "-4":
		return -4
	case "-5":
		return -5
	case "-6":
		return -6
	case "-7":
		return -7
	case "-8":
		return -8
	case "-9":
		return -9
	default:
		return -10
	}
}

func pNum(n int) {
	i := '0'
	if n == 0 {
		os.Stdout.WriteString("0")
		return
	}
	for j := 1; j <= n%10; j++ {
		i++
	}
	for j := -1; j >= n%10; j-- {
		i++
	}
	if n/10 != 0 {
		pNum(n / 10)
	}
	os.Stdout.WriteString(string(i))
}

func str(n int) {
	if n < 0 {
		os.Stdout.WriteString("-")
	}
	pNum(n)
}

func main() {
	args := os.Args[1:]
	if len(args) == 3 {
		if numeric(args[0]) && numeric(args[2]) && goodOperator(args[1]) {
			resultat := 0
			switch args[1] {
			case "+":
				resultat = nbr(args[0]) + nbr(args[2])
				if !(nbr(args[0]) == -10 || nbr(args[2]) == -10) {
					str(resultat)
					os.Stdout.WriteString("\n")
				}
			case "-":
				resultat = nbr(args[0]) - nbr(args[2])
				if !(nbr(args[0]) == -10 || nbr(args[2]) == -10) {
					str(resultat)
					os.Stdout.WriteString("\n")
				}
			case "*":
				resultat = nbr(args[0]) * nbr(args[2])
				if nbr(args[0]) != -10 && nbr(args[2]) != -10 {
					str(resultat)
					os.Stdout.WriteString("\n")
				}
			case "/":
				if nbr(args[2]) == 0 {
					os.Stdout.WriteString("No division by 0")
					os.Stdout.WriteString("\n")
				} else {
					resultat = nbr(args[0]) / nbr(args[2])
					if !(nbr(args[0]) == -10 || nbr(args[2]) == -10) {
						str(resultat)
						os.Stdout.WriteString("\n")
					}
				}
			case "%":
				if nbr(args[2]) == 0 {
					os.Stdout.WriteString("No modulo by 0")
					os.Stdout.WriteString("\n")
				} else {
					resultat = nbr(args[0]) % nbr(args[2])
					if !(nbr(args[0]) == -10 || nbr(args[2]) == -10) {
						str(resultat)
						os.Stdout.WriteString("\n")
					}
				}
			}
		}
	}
}
